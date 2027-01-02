package resource

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/octarq-org/octarq/server/internal/db"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/ontology"
	"github.com/octarq-org/octarq/server/plugin"
	"gorm.io/gorm"
)

type ListInput struct {
	Page     int    `query:"page" json:"page,omitempty" default:"1" minimum:"1"`
	PageSize int    `query:"pageSize" json:"pageSize,omitempty" default:"20" minimum:"1" maximum:"200"`
	Sort     string `query:"sort" json:"sort,omitempty"`
	Filter   string `query:"filter" json:"filter,omitempty"`
	Q        string `query:"q" json:"q,omitempty"`
}

type ListOutput struct {
	Items    []map[string]any `json:"items"`
	Total    int64            `json:"total"`
	Page     int              `json:"page"`
	PageSize int              `json:"pageSize"`
}

type RecordOutput struct {
	Item map[string]any `json:"item"`
}

type GetInput struct {
	ID string `query:"id" json:"id" required:"true"`
}

type DeleteOutput struct {
	OK bool   `json:"ok"`
	ID string `json:"id"`
}

type DeleteInput struct {
	ID string `query:"id" json:"id" required:"true"`
}

type BulkInput struct {
	Action string         `json:"action"`
	IDs    []string       `json:"ids"`
	Patch  map[string]any `json:"patch,omitempty"`
}

type BulkOutput struct {
	Action   string `json:"action"`
	Affected int64  `json:"affected"`
}

type ListSchemasOutput struct {
	Resources []Schema `json:"resources"`
}

type SchemaOutput struct {
	Resource Schema `json:"resource"`
}

type ActionInput struct {
	ID    string         `json:"id" required:"true"`
	Input map[string]any `json:"input,omitempty"`
}

type ActionResult struct {
	Result any `json:"result"`
}

type filterClause struct {
	field string
	op    string
	value any
}

type service struct {
	owner string
	c     *compiled
	db    *gorm.DB
}

func (s *service) list(ctx context.Context, in ListInput) (*ListOutput, error) {
	page := in.Page
	if page < 1 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 200 {
		return nil, invalid("pageSize must be between 1 and 200")
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, ErrNoTenant
	}
	tdb, err := plugin.NewTenantDB(s.db, orgID)
	if err != nil {
		return nil, err
	}
	filters, err := s.parseFilters(in.Filter)
	if err != nil {
		return nil, err
	}
	search := strings.TrimSpace(in.Q)
	if search != "" && len(s.c.searchable) == 0 {
		return nil, invalid("q is not supported because no field is searchable")
	}
	countQ, err := tdb.TableScoped(s.c.table, ontology.ColumnOrgID)
	if err != nil {
		return nil, err
	}
	countQ, err = s.applyQuery(countQ, filters, search)
	if err != nil {
		return nil, err
	}
	var total int64
	if err := countQ.WithContext(ctx).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("resource: count %s: %w", s.c.schema.Slug, err)
	}
	order, err := s.orderClause(in.Sort)
	if err != nil {
		return nil, err
	}
	listQ, err := tdb.TableScoped(s.c.table, ontology.ColumnOrgID)
	if err != nil {
		return nil, err
	}
	listQ, err = s.applyQuery(listQ, filters, search)
	if err != nil {
		return nil, err
	}
	rows := []map[string]any{}
	offset := (page - 1) * pageSize
	err = listQ.WithContext(ctx).Order(order).Limit(pageSize).Offset(offset).Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("resource: list %s: %w", s.c.schema.Slug, err)
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, ontology.FromRow(s.c.spec, row))
	}
	return &ListOutput{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *service) get(ctx context.Context, id string) (*RecordOutput, error) {
	id, err := requireID(id)
	if err != nil {
		return nil, err
	}
	row, err := s.readRow(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	return &RecordOutput{Item: ontology.FromRow(s.c.spec, row)}, nil
}

func (s *service) prepareAdvancedValues(ctx context.Context, orgID uint, values map[string]any) error {
	for name, value := range values {
		f, ok := s.c.fields[name]
		if !ok || !isAdvancedFieldType(f.Type) {
			continue
		}
		if value == nil {
			continue
		}
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("%w: field %q must be a string", ErrInvalidPayload, name)
		}
		switch f.Type {
		case fieldTypeFile:
			if strings.TrimSpace(str) == "" {
				if f.Required {
					return fmt.Errorf("%w: field %q is required", ErrInvalidPayload, name)
				}
				values[name] = ""
				continue
			}
			fileID, err := parsePositiveFileID(str)
			if err != nil {
				return fmt.Errorf("%w: field %q %v", ErrInvalidPayload, name, err)
			}
			var count int64
			if err := s.db.WithContext(ctx).Model(&models.File{}).
				Where("id = ? AND owner_id = ?", fileID, orgID).
				Count(&count).Error; err != nil {
				return fmt.Errorf("resource: verify file %q: %w", name, err)
			}
			if count == 0 {
				return fmt.Errorf("%w: field %q references an unknown file", ErrInvalidPayload, name)
			}
		case fieldTypeRichText:
			sanitized, err := sanitizeRichText(str)
			if err != nil {
				return fmt.Errorf("%w: field %q: %v", ErrInvalidPayload, name, err)
			}
			if strings.TrimSpace(sanitized) == "" {
				if f.Required {
					return fmt.Errorf("%w: field %q is required", ErrInvalidPayload, name)
				}
				values[name] = ""
				continue
			}
			values[name] = sanitized
		case fieldTypeEmail, fieldTypeURL, fieldTypeDate, fieldTypeColor, fieldTypeTime, fieldTypeDecimal:
			normalized, err := normalizeSemanticString(f.Type, f.Required, str)
			if err != nil {
				return fmt.Errorf("%w: field %q: %v", ErrInvalidPayload, name, err)
			}
			values[name] = normalized
		case fieldTypeTags:
			normalized, err := normalizeTags(str, f.Required)
			if err != nil {
				return fmt.Errorf("%w: field %q: %v", ErrInvalidPayload, name, err)
			}
			values[name] = normalized
		case fieldTypeMultiselect:
			normalized, err := normalizeMultiselect(str, f.Options, f.Required)
			if err != nil {
				return fmt.Errorf("%w: field %q: %v", ErrInvalidPayload, name, err)
			}
			values[name] = normalized
		}
	}
	return nil
}

func (s *service) prepareRelationValues(ctx context.Context, orgID uint, values map[string]any) error {
	for name, value := range values {
		f, ok := s.c.fields[name]
		if !ok || f.Relation == nil {
			continue
		}
		if value == nil {
			continue
		}
		targetTable, ok := s.c.relationTables[name]
		if !ok {
			return fmt.Errorf("%w: field %q references unknown resource %q", ErrInvalidPayload, name, f.Relation.Resource)
		}
		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("%w: field %q must be a string", ErrInvalidPayload, name)
		}
		if f.Relation.Many {
			normalized, ids, err := normalizeManyRelation(str, f.Required, f.Type)
			if err != nil {
				return fmt.Errorf("%w: field %q: %v", ErrInvalidPayload, name, err)
			}
			values[name] = normalized
			if len(ids) == 0 {
				continue
			}
			tdb, err := plugin.NewTenantDB(s.db, orgID)
			if err != nil {
				return err
			}
			scope, err := tdb.TableScoped(targetTable, ontology.ColumnOrgID)
			if err != nil {
				return err
			}
			var count int64
			if err := scope.WithContext(ctx).Where("id IN ?", ids).Count(&count).Error; err != nil {
				return fmt.Errorf("resource: verify relation %q: %w", name, err)
			}
			if count != int64(len(ids)) {
				return fmt.Errorf("%w: field %q references an unknown record", ErrInvalidPayload, name)
			}
			continue
		}
		trimmed := strings.TrimSpace(str)
		if trimmed == "" {
			if f.Required {
				return fmt.Errorf("%w: field %q is required", ErrInvalidPayload, name)
			}
			values[name] = ""
			continue
		}
		tdb, err := plugin.NewTenantDB(s.db, orgID)
		if err != nil {
			return err
		}
		scope, err := tdb.TableScoped(targetTable, ontology.ColumnOrgID)
		if err != nil {
			return err
		}
		var count int64
		if err := scope.WithContext(ctx).Where("id = ?", trimmed).Count(&count).Error; err != nil {
			return fmt.Errorf("resource: verify relation %q: %w", name, err)
		}
		if count == 0 {
			return fmt.Errorf("%w: field %q references an unknown record", ErrInvalidPayload, name)
		}
		values[name] = trimmed
	}
	return nil
}

func (s *service) create(ctx context.Context, raw map[string]any) (*RecordOutput, error) {
	if raw == nil {
		return nil, invalid("a JSON object is required")
	}
	payload, err := json.Marshal(raw)
	if err != nil {
		return nil, invalid(err.Error())
	}
	values, err := ontology.DecodeValues(s.c.spec, payload)
	if err != nil {
		return nil, err
	}
	if err := rejectReadOnly(s.c, values); err != nil {
		return nil, err
	}
	if err := validateOptions(s.c, values); err != nil {
		return nil, err
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, ErrNoTenant
	}
	if err := s.prepareAdvancedValues(ctx, orgID, values); err != nil {
		return nil, err
	}
	if err := s.prepareRelationValues(ctx, orgID, values); err != nil {
		return nil, err
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	row := make(map[string]any, len(values)+5)
	for k, v := range values {
		row[k] = v
	}
	row[ontology.ColumnID] = id
	row[ontology.ColumnOrgID] = orgID
	row[ontology.ColumnCreatedAt] = now
	row[ontology.ColumnUpdatedAt] = now
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tdb, err := plugin.NewTenantDB(tx, orgID)
		if err != nil {
			return err
		}
		scope, err := tdb.TableScoped(s.c.table, ontology.ColumnOrgID)
		if err != nil {
			return err
		}
		if err := scope.Create(row).Error; err != nil {
			return err
		}
		return s.audit(tx, ctx, "create", id, map[string]any{"resource": s.c.schema.Slug, "id": id})
	})
	if err != nil {
		return nil, err
	}
	fetched, err := s.readRow(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	return &RecordOutput{Item: ontology.FromRow(s.c.spec, fetched)}, nil
}

func (s *service) update(ctx context.Context, raw map[string]any) (*RecordOutput, error) {
	if raw == nil {
		return nil, invalid("a JSON object is required")
	}
	idValue, ok := raw["id"]
	if !ok {
		return nil, invalid("id is required")
	}
	id, ok := idValue.(string)
	if !ok {
		return nil, invalid("id must be a string")
	}
	id, err := requireID(id)
	if err != nil {
		return nil, err
	}
	patchRaw := make(map[string]any, len(raw)-1)
	for k, v := range raw {
		if k == "id" {
			continue
		}
		patchRaw[k] = v
	}
	payload, err := json.Marshal(patchRaw)
	if err != nil {
		return nil, invalid(err.Error())
	}
	values, err := ontology.DecodePatch(s.c.spec, payload)
	if err != nil {
		return nil, err
	}
	if err := rejectReadOnly(s.c, values); err != nil {
		return nil, err
	}
	if err := validateOptions(s.c, values); err != nil {
		return nil, err
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, ErrNoTenant
	}
	if err := s.prepareAdvancedValues(ctx, orgID, values); err != nil {
		return nil, err
	}
	if err := s.prepareRelationValues(ctx, orgID, values); err != nil {
		return nil, err
	}
	var fetched map[string]any
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		row, err := s.readRowTx(ctx, tx, orgID, id)
		if err != nil {
			return err
		}
		fetched = row
		if len(values) == 0 {
			return nil
		}
		values[ontology.ColumnUpdatedAt] = time.Now().UTC()
		tdb, err := plugin.NewTenantDB(tx, orgID)
		if err != nil {
			return err
		}
		scope, err := tdb.TableScoped(s.c.table, ontology.ColumnOrgID)
		if err != nil {
			return err
		}
		if err := scope.Where("id = ?", id).Updates(values).Error; err != nil {
			return err
		}
		fields := make([]string, 0, len(values))
		for name := range patchRaw {
			fields = append(fields, name)
		}
		if err := s.audit(tx, ctx, "update", id, map[string]any{"resource": s.c.schema.Slug, "id": id, "fields": fields}); err != nil {
			return err
		}
		row, err = s.readRowTx(ctx, tx, orgID, id)
		fetched = row
		return err
	})
	if err != nil {
		return nil, err
	}
	return &RecordOutput{Item: ontology.FromRow(s.c.spec, fetched)}, nil
}

func (s *service) remove(ctx context.Context, id string) (*DeleteOutput, error) {
	id, err := requireID(id)
	if err != nil {
		return nil, err
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, ErrNoTenant
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tdb, err := plugin.NewTenantDB(tx, orgID)
		if err != nil {
			return err
		}
		scope, err := tdb.TableScoped(s.c.table, ontology.ColumnOrgID)
		if err != nil {
			return err
		}
		res := scope.Where("id = ?", id).Delete(nil)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		return s.audit(tx, ctx, "delete", id, map[string]any{"resource": s.c.schema.Slug, "id": id})
	})
	if err != nil {
		return nil, err
	}
	return &DeleteOutput{OK: true, ID: id}, nil
}

func (s *service) bulk(ctx context.Context, in BulkInput) (*BulkOutput, error) {
	action := strings.TrimSpace(in.Action)
	if action != "delete" && action != "update" {
		return nil, fmt.Errorf("%w: action must be delete or update", ErrInvalidBulk)
	}
	ids, err := cleanIDs(in.IDs)
	if err != nil {
		return nil, err
	}
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, ErrNoTenant
	}
	var values map[string]any
	if action == "update" {
		if len(in.Patch) == 0 {
			return nil, fmt.Errorf("%w: update needs a non-empty patch", ErrInvalidBulk)
		}
		payload, err := json.Marshal(in.Patch)
		if err != nil {
			return nil, invalid(err.Error())
		}
		values, err = ontology.DecodePatch(s.c.spec, payload)
		if err != nil {
			return nil, err
		}
		if err := rejectReadOnly(s.c, values); err != nil {
			return nil, err
		}
		if err := validateOptions(s.c, values); err != nil {
			return nil, err
		}
		if err := s.prepareAdvancedValues(ctx, orgID, values); err != nil {
			return nil, err
		}
		if err := s.prepareRelationValues(ctx, orgID, values); err != nil {
			return nil, err
		}
		if len(values) == 0 {
			return nil, fmt.Errorf("%w: update needs at least one field", ErrInvalidBulk)
		}
		values[ontology.ColumnUpdatedAt] = time.Now().UTC()
	}
	var affected int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tdb, err := plugin.NewTenantDB(tx, orgID)
		if err != nil {
			return err
		}
		scope, err := tdb.TableScoped(s.c.table, ontology.ColumnOrgID)
		if err != nil {
			return err
		}
		if action == "delete" {
			res := scope.Where("id IN ?", ids).Delete(nil)
			if res.Error != nil {
				return res.Error
			}
			affected = res.RowsAffected
		} else {
			res := scope.Where("id IN ?", ids).Updates(values)
			if res.Error != nil {
				return res.Error
			}
			affected = res.RowsAffected
		}
		meta := map[string]any{"resource": s.c.schema.Slug, "ids": ids, "affected": affected}
		if action == "update" {
			fields := make([]string, 0, len(in.Patch))
			for name := range in.Patch {
				fields = append(fields, name)
			}
			meta["fields"] = fields
		}
		return s.audit(tx, ctx, "bulk_"+action, "", meta)
	})
	if err != nil {
		return nil, err
	}
	return &BulkOutput{Action: action, Affected: affected}, nil
}

func (s *service) runAction(ctx context.Context, ca compiledAction, in ActionInput) (*ActionResult, error) {
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, ErrNoTenant
	}
	id, err := requireID(in.ID)
	if err != nil {
		return nil, err
	}
	row, err := s.readRow(ctx, s.db, id)
	if err != nil {
		return nil, err
	}
	record := ontology.FromRow(s.c.spec, row)
	updateRecord := func(values map[string]any) (map[string]any, error) {
		if values == nil {
			return nil, invalid("a JSON object is required")
		}
		merged := make(map[string]any, len(values)+1)
		for k, v := range values {
			merged[k] = v
		}
		merged["id"] = id
		out, err := s.update(ctx, merged)
		if err != nil {
			return nil, err
		}
		return out.Item, nil
	}
	ac := ActionContext{
		OrgID:        orgID,
		ActorID:      plugin.UserIDFromContext(ctx),
		Record:       record,
		Input:        in.Input,
		UpdateRecord: updateRecord,
	}
	res, err := ca.action.Handler(ctx, ac)
	if err != nil {
		return nil, err
	}
	if err := s.audit(s.db, ctx, "action."+ca.action.Name, id, map[string]any{
		"resource": s.c.schema.Slug,
		"action":   ca.action.Name,
		"id":       id,
	}); err != nil {
		return nil, err
	}
	return &ActionResult{Result: res}, nil
}

func (s *service) readRow(ctx context.Context, gdb *gorm.DB, id string) (map[string]any, error) {
	orgID := plugin.OrgIDFromContext(ctx)
	if orgID == 0 {
		return nil, ErrNoTenant
	}
	return s.readRowTx(ctx, gdb, orgID, id)
}

func (s *service) readRowTx(ctx context.Context, gdb *gorm.DB, orgID uint, id string) (map[string]any, error) {
	tdb, err := plugin.NewTenantDB(gdb, orgID)
	if err != nil {
		return nil, err
	}
	scope, err := tdb.TableScoped(s.c.table, ontology.ColumnOrgID)
	if err != nil {
		return nil, err
	}
	rows := []map[string]any{}
	if err := scope.WithContext(ctx).Where("id = ?", id).Limit(1).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("resource: read %s: %w", s.c.schema.Slug, err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return rows[0], nil
}

func (s *service) audit(tx *gorm.DB, ctx context.Context, verb, id string, meta map[string]any) error {
	orgID := plugin.OrgIDFromContext(ctx)
	metaJSON, err := json.Marshal(meta)
	if err != nil {
		return err
	}
	entry := models.AuditLog{
		OrgID:      orgID,
		ActorID:    plugin.UserIDFromContext(ctx),
		Action:     "resource." + s.c.schema.Slug + "." + verb,
		TargetType: "resource",
		TargetID:   0,
		Meta:       string(metaJSON),
		CreatedAt:  time.Now().UTC(),
	}
	if err := tx.WithContext(ctx).Create(&entry).Error; err != nil {
		return fmt.Errorf("resource: write audit: %w", err)
	}
	return nil
}

func (s *service) parseFilters(raw string) ([]filterClause, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil {
		return nil, fmt.Errorf("%w: filter must be a JSON object", ErrInvalidFilter)
	}
	if obj == nil {
		return nil, fmt.Errorf("%w: filter must be a JSON object", ErrInvalidFilter)
	}
	out := make([]filterClause, 0, len(obj))
	for name, value := range obj {
		f, ok := s.c.fields[name]
		if !ok || !s.c.filterable[name] {
			return nil, fmt.Errorf("%w: field %q is not filterable", ErrInvalidFilter, name)
		}
		if ops, isMap := value.(map[string]any); isMap {
			if len(ops) == 0 {
				return nil, fmt.Errorf("%w: field %q has an empty filter", ErrInvalidFilter, name)
			}
			for op, opValue := range ops {
				switch op {
				case "eq", "ne", "gte", "lte":
					coerced, err := s.coerceFilter(f, opValue)
					if err != nil {
						return nil, err
					}
					out = append(out, filterClause{field: name, op: op, value: coerced})
				case "contains", "startsWith":
					if !isStringBackedFieldType(f.Type) {
						return nil, fmt.Errorf("%w: %s only applies to string fields", ErrInvalidFilter, op)
					}
					text, isText := opValue.(string)
					if !isText {
						return nil, fmt.Errorf("%w: %s needs a string value", ErrInvalidFilter, op)
					}
					out = append(out, filterClause{field: name, op: op, value: text})
				default:
					return nil, fmt.Errorf("%w: unknown operator %q", ErrInvalidFilter, op)
				}
			}
			continue
		}
		coerced, err := s.coerceFilter(f, value)
		if err != nil {
			return nil, err
		}
		out = append(out, filterClause{field: name, op: "eq", value: coerced})
	}
	return out, nil
}

func (s *service) coerceFilter(f Field, value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	payload, err := json.Marshal(map[string]any{f.Name: value})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidFilter, err)
	}
	coerced, err := ontology.DecodePatch(s.c.spec, payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidFilter, err)
	}
	v, ok := coerced[f.Name]
	if !ok {
		return nil, fmt.Errorf("%w: field %q is invalid", ErrInvalidFilter, f.Name)
	}
	return v, nil
}

func (s *service) applyQuery(q *gorm.DB, filters []filterClause, search string) (*gorm.DB, error) {
	dial, err := ontology.DialectFor(s.db.Name())
	if err != nil {
		return nil, err
	}
	for _, clause := range filters {
		col := dial.Quote(clause.field)
		switch clause.op {
		case "eq":
			if clause.value == nil {
				q = q.Where(col + " IS NULL")
			} else {
				q = q.Where(col+" = ?", clause.value)
			}
		case "ne":
			if clause.value == nil {
				q = q.Where(col + " IS NOT NULL")
			} else {
				q = q.Where(col+" <> ?", clause.value)
			}
		case "gte":
			q = q.Where(col+" >= ?", clause.value)
		case "lte":
			q = q.Where(col+" <= ?", clause.value)
		case "contains":
			q = q.Where("LOWER("+col+") LIKE LOWER(?) ESCAPE '!'", "%"+escapeLike(fmt.Sprint(clause.value))+"%")
		case "startsWith":
			q = q.Where("LOWER("+col+") LIKE LOWER(?) ESCAPE '!'", escapeLike(fmt.Sprint(clause.value))+"%")
		default:
			return nil, ErrInvalidFilter
		}
	}
	if search != "" {
		parts := make([]string, 0, len(s.c.searchable))
		args := make([]any, 0, len(s.c.searchable))
		pattern := "%" + escapeLike(search) + "%"
		for _, name := range s.c.searchable {
			parts = append(parts, "LOWER("+dial.Quote(name)+") LIKE LOWER(?) ESCAPE '!'")
			args = append(args, pattern)
		}
		q = q.Where("("+strings.Join(parts, " OR ")+")", args...)
	}
	return q, nil
}

func escapeLike(s string) string {
	r := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	return r.Replace(s)
}

func (s *service) orderClause(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "created_at DESC", nil
	}
	dial, err := ontology.DialectFor(s.db.Name())
	if err != nil {
		return "", err
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		dir := "ASC"
		if strings.HasPrefix(name, "-") {
			dir = "DESC"
			name = strings.TrimPrefix(name, "-")
		}
		if !s.c.sortable[name] {
			return "", fmt.Errorf("%w: %q", ErrInvalidSort, name)
		}
		out = append(out, dial.Quote(name)+" "+dir)
	}
	if len(out) == 0 {
		return "created_at DESC", nil
	}
	return strings.Join(out, ", "), nil
}

func requireID(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", invalid("id is required")
	}
	return id, nil
}

func cleanIDs(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: ids is required", ErrInvalidBulk)
	}
	if len(ids) > 200 {
		return nil, fmt.Errorf("%w: at most 200 ids are allowed", ErrInvalidBulk)
	}
	seen := make(map[string]bool, len(ids))
	out := make([]string, 0, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		if id == "" {
			return nil, fmt.Errorf("%w: ids cannot contain a blank value", ErrInvalidBulk)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, nil
}

func invalid(msg string) error {
	return fmt.Errorf("%w: %s", ErrInvalidPayload, msg)
}

func (s *service) schemaOutput() Schema {
	return s.c.publicSchema()
}

func (s *service) register(ctx *plugin.Context) error {
	if ctx == nil {
		return errors.New("resource: plugin context is required")
	}
	if ctx.RegisterEndpoint == nil {
		return errors.New("resource: endpoint registration is unavailable")
	}
	c := s.c
	slug := c.schema.Slug
	err := plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[ListInput, ListOutput]{
		Name:        "resource_" + slug + "_list",
		MCPToolName: "resource_" + slug + "_list",
		Summary:     "List " + c.schema.PluralLabel,
		Description: "List " + c.schema.Slug + " records with pagination, filtering, sorting and search.",
		Method:      http.MethodGet,
		Path:        "/api/resources/" + slug,
		RequireAuth: true,
		RequireRole: c.readRoles,
		ExposeMCP:   true,
		Handler: func(ctx context.Context, in ListInput) (*ListOutput, error) {
			out, err := s.list(ctx, in)
			return out, agentError(err)
		},
	})
	if err != nil {
		return err
	}
	err = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[GetInput, RecordOutput]{
		Name:        "resource_" + slug + "_get",
		MCPToolName: "resource_" + slug + "_get",
		Summary:     "Read a " + c.schema.Label,
		Description: "Read one " + c.schema.Slug + " record by id.",
		Method:      http.MethodGet,
		Path:        "/api/resources/" + slug + "/get",
		RequireAuth: true,
		RequireRole: c.readRoles,
		ExposeMCP:   true,
		Handler: func(ctx context.Context, in GetInput) (*RecordOutput, error) {
			out, err := s.get(ctx, in.ID)
			return out, agentError(err)
		},
	})
	if err != nil {
		return err
	}
	err = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[map[string]any, RecordOutput]{
		Name:        "resource_" + slug + "_create",
		MCPToolName: "resource_" + slug + "_create",
		Summary:     "Create a " + c.schema.Label,
		Description: "Create a " + c.schema.Slug + " record from declared fields.",
		Method:      http.MethodPost,
		Path:        "/api/resources/" + slug,
		RequireAuth: true,
		RequireRole: c.writeRoles,
		RiskLevel:   plugin.RiskLevelWrite,
		ExposeMCP:   true,
		Handler: func(ctx context.Context, in map[string]any) (*RecordOutput, error) {
			out, err := s.create(ctx, in)
			return out, agentError(err)
		},
	})
	if err != nil {
		return err
	}
	err = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[map[string]any, RecordOutput]{
		Name:        "resource_" + slug + "_update",
		MCPToolName: "resource_" + slug + "_update",
		Summary:     "Update a " + c.schema.Label,
		Description: "Update one " + c.schema.Slug + " record by id and declared fields.",
		Method:      http.MethodPatch,
		Path:        "/api/resources/" + slug,
		RequireAuth: true,
		RequireRole: c.writeRoles,
		RiskLevel:   plugin.RiskLevelWrite,
		ExposeMCP:   true,
		Handler: func(ctx context.Context, in map[string]any) (*RecordOutput, error) {
			out, err := s.update(ctx, in)
			return out, agentError(err)
		},
	})
	if err != nil {
		return err
	}
	err = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[DeleteInput, DeleteOutput]{
		Name:            "resource_" + slug + "_delete",
		MCPToolName:     "resource_" + slug + "_delete",
		Summary:         "Delete a " + c.schema.Label,
		Description:     "Delete one " + c.schema.Slug + " record by id.",
		Method:          http.MethodDelete,
		Path:            "/api/resources/" + slug + "/delete",
		RequireAuth:     true,
		RequireRole:     c.writeRoles,
		RiskLevel:       plugin.RiskLevelDestructive,
		RequireApproval: true,
		ExposeMCP:       true,
		Handler: func(ctx context.Context, in DeleteInput) (*DeleteOutput, error) {
			out, err := s.remove(ctx, in.ID)
			return out, agentError(err)
		},
	})
	if err != nil {
		return err
	}
	err = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[BulkInput, BulkOutput]{
		Name:            "resource_" + slug + "_bulk",
		MCPToolName:     "resource_" + slug + "_bulk",
		Summary:         "Bulk update or delete " + c.schema.PluralLabel,
		Description:     "Apply one update patch or delete to up to 200 records of " + c.schema.Slug + ".",
		Method:          http.MethodPost,
		Path:            "/api/resources/" + slug + "/bulk",
		RequireAuth:     true,
		RequireRole:     c.writeRoles,
		RiskLevel:       plugin.RiskLevelDestructive,
		RequireApproval: true,
		ExposeMCP:       true,
		Handler: func(ctx context.Context, in BulkInput) (*BulkOutput, error) {
			out, err := s.bulk(ctx, in)
			return out, agentError(err)
		},
	})
	if err != nil {
		return err
	}
	err = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[struct{}, SchemaOutput]{
		Name:        "resource_" + slug + "_schema",
		MCPToolName: "resource_" + slug + "_schema",
		Summary:     "Describe " + c.schema.Label + " fields",
		Description: "Return the schema and capabilities of the " + c.schema.Slug + " resource.",
		Method:      http.MethodGet,
		Path:        "/api/resources/" + slug + "/schema",
		RequireAuth: true,
		RequireRole: c.readRoles,
		ExposeMCP:   true,
		Handler: func(ctx context.Context, _ struct{}) (*SchemaOutput, error) {
			return &SchemaOutput{Resource: s.schemaOutput()}, nil
		},
	})
	if err != nil {
		return err
	}
	for _, ca := range c.actions {
		act := ca
		riskLevel := plugin.RiskLevelWrite
		requireApproval := false
		if act.action.Variant == "destructive" {
			riskLevel = plugin.RiskLevelDestructive
			requireApproval = true
		}
		desc := strings.TrimSpace(act.action.Description)
		if desc == "" {
			desc = "Run " + act.action.Name + " action on a " + c.schema.Slug + " record."
		}
		epName := "resource_" + slug + "_action_" + act.action.Name
		err = plugin.RegisterEndpoint(ctx, plugin.EndpointSpec[ActionInput, ActionResult]{
			Name:            epName,
			MCPToolName:     epName,
			Summary:         act.action.Label + " " + c.schema.Label,
			Description:     desc,
			Method:          http.MethodPost,
			Path:            "/api/resources/" + slug + "/actions/" + act.action.Name,
			RequireAuth:     true,
			RequireRole:     act.roles,
			RiskLevel:       riskLevel,
			RequireApproval: requireApproval,
			ExposeMCP:       act.action.ExposeMCP,
			Handler: func(ctx context.Context, in ActionInput) (*ActionResult, error) {
				out, err := s.runAction(ctx, act, in)
				return out, agentError(err)
			},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func agentError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := plugin.AsAgentError(err); ok {
		return err
	}
	var issues ontology.Errors
	if errors.As(err, &issues) {
		return plugin.NewAgentError(422, "INVALID_VALUES", issues.Error(), "Correct the listed fields and send the request again.", false)
	}
	switch {
	case errors.Is(err, ErrNotFound):
		return plugin.NewAgentError(404, "NOT_FOUND", "Record not found.", "", false)
	case errors.Is(err, ErrNoTenant):
		return plugin.NewAgentError(401, "UNAUTHENTICATED", "Sign in to continue.", "", false)
	case errors.Is(err, ErrNoDatabase):
		return plugin.NewAgentError(503, "DATABASE_UNAVAILABLE", ErrNoDatabase.Error(), "", true)
	case errors.Is(err, ErrInvalidPayload), errors.Is(err, ErrInvalidFilter), errors.Is(err, ErrInvalidSort), errors.Is(err, ErrInvalidBulk):
		return plugin.NewAgentError(422, "INVALID_ARGUMENT", err.Error(), "", false)
	case db.IsDuplicateKey(err):
		return plugin.NewAgentError(409, "CONFLICT", "A record with the same unique field value already exists.", "", false)
	}
	return plugin.NewAgentError(500, "INTERNAL", "The request failed. Try again.", "", true)
}
