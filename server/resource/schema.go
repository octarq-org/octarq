package resource

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/octarq-org/octarq/server/ontology"
)

type Relation struct {
	Resource   string `json:"resource"`
	LabelField string `json:"labelField"`
	Many       bool   `json:"many,omitempty"`
}

type ActionContext struct {
	OrgID        uint
	ActorID      uint
	Record       map[string]any
	Input        map[string]any
	UpdateRecord func(values map[string]any) (map[string]any, error)
}

type ActionHandler func(context.Context, ActionContext) (any, error)

type Action struct {
	Name        string        `json:"name"`
	Label       string        `json:"label"`
	Description string        `json:"description,omitempty"`
	Variant     string        `json:"variant,omitempty"`
	Confirm     string        `json:"confirm,omitempty"`
	Roles       []string      `json:"roles,omitempty"`
	ExposeMCP   bool          `json:"exposeMCP,omitempty"`
	Handler     ActionHandler `json:"-"`
}

type Field struct {
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	Label      string    `json:"label,omitempty"`
	Widget     string    `json:"widget,omitempty"`
	Required   bool      `json:"required,omitempty"`
	Unique     bool      `json:"unique,omitempty"`
	Indexed    bool      `json:"indexed,omitempty"`
	ListColumn bool      `json:"listColumn,omitempty"`
	Filterable bool      `json:"filterable,omitempty"`
	Sortable   bool      `json:"sortable,omitempty"`
	ReadOnly   bool      `json:"readOnly,omitempty"`
	Default    *string   `json:"default,omitempty"`
	Options    []string  `json:"options,omitempty"`
	Relation   *Relation `json:"relation,omitempty"`
}

type HookContext struct {
	OrgID    uint
	ActorID  uint
	Resource string
	ID       string
	Record   map[string]any
	Previous map[string]any
}

type Hooks struct {
	BeforeCreate func(ctx context.Context, h HookContext) error
	AfterCreate  func(ctx context.Context, h HookContext) error
	BeforeUpdate func(ctx context.Context, h HookContext) error
	AfterUpdate  func(ctx context.Context, h HookContext) error
	BeforeDelete func(ctx context.Context, h HookContext) error
	AfterDelete  func(ctx context.Context, h HookContext) error
}

type Schema struct {
	Slug         string   `json:"slug"`
	Label        string   `json:"label"`
	PluralLabel  string   `json:"pluralLabel,omitempty"`
	Icon         string   `json:"icon,omitempty"`
	Description  string   `json:"description,omitempty"`
	Fields       []Field  `json:"fields"`
	SearchFields []string `json:"searchFields,omitempty"`
	ReadRoles    []string `json:"readRoles,omitempty"`
	WriteRoles   []string `json:"writeRoles,omitempty"`
	Actions      []Action `json:"actions,omitempty"`
	Hooks        *Hooks   `json:"-"`
}

type compiledAction struct {
	action Action
	roles  []string
}

type compiled struct {
	schema         Schema
	spec           ontology.Spec
	table          string
	fields         map[string]Field
	relationTables map[string]string
	filterable     map[string]bool
	sortable       map[string]bool
	searchable     []string
	readRoles      []string
	writeRoles     []string
	actions        []compiledAction
}

var (
	ErrNoOwner        = errors.New("resource: plugin owner is required")
	ErrNoSchemas      = errors.New("resource: at least one resource schema is required")
	ErrNoDatabase     = errors.New("resource: the host provided no database")
	ErrNoTenant       = errors.New("resource: no workspace in this request")
	ErrNotFound       = errors.New("resource: record not found")
	ErrInvalidFilter  = errors.New("resource: invalid filter")
	ErrInvalidSort    = errors.New("resource: invalid sort")
	ErrInvalidPayload = errors.New("resource: invalid payload")
	ErrInvalidBulk    = errors.New("resource: invalid bulk request")
)

var ownerPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,40}$`)

func defaultReadRoles() []string { return []string{"owner", "admin", "member"} }

func defaultWriteRoles() []string { return []string{"owner", "admin"} }

func compileAll(schemas []Schema) ([]*compiled, error) {
	if len(schemas) == 0 {
		return nil, ErrNoSchemas
	}
	bySlug := make(map[string]*compiled, len(schemas))
	out := make([]*compiled, 0, len(schemas))
	for _, schema := range schemas {
		c, err := compile(schema)
		if err != nil {
			return nil, err
		}
		if _, dup := bySlug[c.schema.Slug]; dup {
			return nil, fmt.Errorf("resource: duplicate resource slug %q", c.schema.Slug)
		}
		bySlug[c.schema.Slug] = c
		out = append(out, c)
	}
	if err := validateRelations(out, bySlug); err != nil {
		return nil, err
	}
	return out, nil
}

func validateRelations(compiledList []*compiled, bySlug map[string]*compiled) error {
	for _, c := range compiledList {
		for _, f := range c.schema.Fields {
			if f.Relation == nil {
				continue
			}
			if f.Type != string(ontology.TypeString) && f.Type != string(ontology.TypeUUID) {
				return fmt.Errorf("%w: resource %q field %q relation requires a string or uuid type", ErrInvalidPayload, c.schema.Slug, f.Name)
			}
			target, ok := bySlug[f.Relation.Resource]
			if !ok {
				return fmt.Errorf("%w: resource %q field %q relation references unknown resource %q", ErrInvalidPayload, c.schema.Slug, f.Name, f.Relation.Resource)
			}
			if strings.TrimSpace(f.Relation.LabelField) == "" {
				return fmt.Errorf("%w: resource %q field %q relation requires a non-empty labelField", ErrInvalidPayload, c.schema.Slug, f.Name)
			}
			tf, ok := target.fields[f.Relation.LabelField]
			if !ok {
				return fmt.Errorf("%w: resource %q field %q relation labelField %q not found on %q", ErrInvalidPayload, c.schema.Slug, f.Name, f.Relation.LabelField, target.schema.Slug)
			}
			if tf.Type != string(ontology.TypeString) && tf.Type != string(ontology.TypeText) {
				return fmt.Errorf("%w: resource %q field %q relation labelField %q must be a string or text field", ErrInvalidPayload, c.schema.Slug, f.Name, f.Relation.LabelField)
			}
			if tf.ReadOnly {
				return fmt.Errorf("%w: resource %q field %q relation labelField %q cannot be read-only", ErrInvalidPayload, c.schema.Slug, f.Name, f.Relation.LabelField)
			}
			c.relationTables[f.Name] = target.table
		}
	}
	return nil
}

func compile(schema Schema) (*compiled, error) {
	if strings.TrimSpace(schema.Label) == "" {
		return nil, fmt.Errorf("resource: resource %q needs a label", schema.Slug)
	}
	if len(schema.Fields) == 0 {
		return nil, fmt.Errorf("resource: resource %q needs at least one field", schema.Slug)
	}
	spec := ontology.Spec{
		Slug:        schema.Slug,
		Label:       schema.Label,
		PluralLabel: schema.PluralLabel,
		Icon:        schema.Icon,
		Scope:       ontology.ScopeOrg,
		Fields:      make([]ontology.Field, 0, len(schema.Fields)),
		Operations:  ontology.AllowAllOperations(),
	}
	fields := make(map[string]Field, len(schema.Fields))
	explicitFilter := false
	explicitSort := false
	for _, f := range schema.Fields {
		if _, dup := fields[f.Name]; dup {
			return nil, fmt.Errorf("resource: resource %q has duplicate field %q", schema.Slug, f.Name)
		}
		storageType := ontology.FieldType(f.Type)
		storageWidget := ontology.Widget(f.Widget)
		defaultVal := f.Default
		switch {
		case f.Type == fieldTypeMultiselect:
			if len(f.Options) == 0 {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q requires non-empty options", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Relation != nil {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot declare relation", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Default != nil {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot declare default", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Unique {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot be unique", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Indexed {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot be indexed", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			storageType = ontology.TypeJSON
			if f.Widget == widgetMultiselect {
				storageWidget = ""
			}
		case isRestrictedAdvancedFieldType(f.Type):
			if len(f.Options) > 0 {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot declare options", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Relation != nil {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot declare relation", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Default != nil {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot declare default", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Unique {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot be unique", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Indexed {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot be indexed", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Type == fieldTypeTags {
				storageType = ontology.TypeJSON
				if f.Widget == widgetTags {
					storageWidget = ""
				}
			} else {
				storageType = ontology.TypeText
				if (f.Type == fieldTypeFile && f.Widget == widgetUpload) || (f.Type == fieldTypeRichText && f.Widget == widgetRichText) {
					storageWidget = ""
				}
			}
		case isStringSemanticFieldType(f.Type):
			if len(f.Options) > 0 {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot declare options", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Relation != nil {
				return nil, fmt.Errorf("%w: resource %q field %q of type %q cannot declare relation", ErrInvalidPayload, schema.Slug, f.Name, f.Type)
			}
			if f.Default != nil {
				canonical, err := normalizeSemanticString(f.Type, f.Required, *f.Default)
				if err != nil {
					return nil, fmt.Errorf("%w: resource %q field %q default: %v", ErrInvalidPayload, schema.Slug, f.Name, err)
				}
				defaultVal = &canonical
			}
			storageType = ontology.TypeString
			if (f.Type == fieldTypeEmail && f.Widget == widgetEmail) ||
				(f.Type == fieldTypeURL && f.Widget == widgetURL) ||
				(f.Type == fieldTypeDate && f.Widget == widgetDate) ||
				(f.Type == fieldTypeColor && f.Widget == widgetColor) ||
				(f.Type == fieldTypeTime && f.Widget == widgetTime) ||
				(f.Type == fieldTypeDecimal && f.Widget == widgetDecimal) {
				storageWidget = ""
			}
			if f.Filterable {
				explicitFilter = true
			}
			if f.Sortable {
				explicitSort = true
			}
		default:
			if isManyRelationField(f) {
				if f.Type != string(ontology.TypeString) && f.Type != string(ontology.TypeUUID) {
					return nil, fmt.Errorf("%w: resource %q field %q relation requires a string or uuid type", ErrInvalidPayload, schema.Slug, f.Name)
				}
				if len(f.Options) > 0 {
					return nil, fmt.Errorf("%w: resource %q field %q many relation cannot declare options", ErrInvalidPayload, schema.Slug, f.Name)
				}
				if f.Default != nil {
					return nil, fmt.Errorf("%w: resource %q field %q many relation cannot declare default", ErrInvalidPayload, schema.Slug, f.Name)
				}
				if f.Unique {
					return nil, fmt.Errorf("%w: resource %q field %q many relation cannot be unique", ErrInvalidPayload, schema.Slug, f.Name)
				}
				if f.Indexed {
					return nil, fmt.Errorf("%w: resource %q field %q many relation cannot be indexed", ErrInvalidPayload, schema.Slug, f.Name)
				}
				storageType = ontology.TypeJSON
			} else {
				if f.Filterable {
					explicitFilter = true
				}
				if f.Sortable {
					explicitSort = true
				}
			}
		}
		fields[f.Name] = f
		spec.Fields = append(spec.Fields, ontology.Field{
			Name:       f.Name,
			Type:       storageType,
			Required:   f.Required,
			Unique:     f.Unique,
			Indexed:    f.Indexed,
			Default:    defaultVal,
			Label:      f.Label,
			Widget:     storageWidget,
			ListColumn: f.ListColumn,
		})
	}
	if err := ontology.Validate(spec); err != nil {
		return nil, fmt.Errorf("resource: resource %q is invalid: %w", schema.Slug, err)
	}
	c := &compiled{
		schema:         schema,
		spec:           spec,
		table:          ontology.TableName(schema.Slug),
		fields:         fields,
		relationTables: map[string]string{},
		filterable:     map[string]bool{},
		sortable:       map[string]bool{},
		searchable:     make([]string, 0),
		readRoles:      append([]string(nil), schema.ReadRoles...),
		writeRoles:     append([]string(nil), schema.WriteRoles...),
	}
	if len(c.readRoles) == 0 {
		c.readRoles = defaultReadRoles()
	}
	if len(c.writeRoles) == 0 {
		c.writeRoles = defaultWriteRoles()
	}
	for _, roles := range [][]string{c.readRoles, c.writeRoles} {
		for _, r := range roles {
			if r != "owner" && r != "admin" && r != "member" {
				return nil, fmt.Errorf("resource: resource %q has unknown role %q", schema.Slug, r)
			}
		}
	}
	for _, f := range schema.Fields {
		if f.ReadOnly {
			if len(f.Options) > 0 {
				return nil, fmt.Errorf("%w: resource %q read-only field %q cannot declare options", ErrInvalidPayload, schema.Slug, f.Name)
			}
			if f.Required && f.Default == nil {
				return nil, fmt.Errorf("%w: resource %q read-only field %q cannot be required without a default", ErrInvalidPayload, schema.Slug, f.Name)
			}
		}
		if len(f.Options) > 0 {
			if f.Type != string(ontology.TypeString) && f.Type != string(ontology.TypeText) && f.Type != fieldTypeMultiselect {
				return nil, fmt.Errorf("%w: resource %q field %q options require a string, text, or multiselect type", ErrInvalidPayload, schema.Slug, f.Name)
			}
			seenOpt := map[string]bool{}
			for _, opt := range f.Options {
				if strings.TrimSpace(opt) == "" {
					return nil, fmt.Errorf("%w: resource %q field %q has a blank option", ErrInvalidPayload, schema.Slug, f.Name)
				}
				if seenOpt[opt] {
					return nil, fmt.Errorf("%w: resource %q field %q has a duplicate option %q", ErrInvalidPayload, schema.Slug, f.Name, opt)
				}
				seenOpt[opt] = true
			}
		}
		if isRestrictedAdvancedFieldType(f.Type) || f.Type == fieldTypeMultiselect || isManyRelationField(f) {
			continue
		}
		kind := ontology.FieldType(f.Type)
		if isStringSemanticFieldType(f.Type) {
			kind = ontology.TypeString
		}
		if explicitFilter {
			if f.Filterable {
				c.filterable[f.Name] = true
			}
		} else if kind != ontology.TypeJSON {
			c.filterable[f.Name] = true
		}
		if explicitSort {
			if f.Sortable {
				c.sortable[f.Name] = true
			}
		} else if kind != ontology.TypeJSON {
			c.sortable[f.Name] = true
		}
		if kind == ontology.TypeString || kind == ontology.TypeText {
			c.searchable = append(c.searchable, f.Name)
		}
	}
	for _, sys := range []string{ontology.ColumnID, ontology.ColumnCreatedAt, ontology.ColumnUpdatedAt} {
		c.sortable[sys] = true
	}
	if len(schema.SearchFields) > 0 {
		c.searchable = c.searchable[:0]
		for _, name := range schema.SearchFields {
			f, ok := fields[name]
			if !ok {
				return nil, fmt.Errorf("%w: resource %q search field %q is not declared", ErrInvalidPayload, schema.Slug, name)
			}
			if !isStringBackedFieldType(f.Type) || isManyRelationField(f) {
				return nil, fmt.Errorf("%w: resource %q search field %q must be a string or text field", ErrInvalidPayload, schema.Slug, name)
			}
			c.searchable = append(c.searchable, name)
		}
	}
	if len(schema.Actions) > 0 {
		seenActions := make(map[string]bool, len(schema.Actions))
		c.actions = make([]compiledAction, 0, len(schema.Actions))
		for _, a := range schema.Actions {
			if !ownerPattern.MatchString(a.Name) {
				return nil, fmt.Errorf("%w: resource %q has invalid action name %q", ErrInvalidPayload, schema.Slug, a.Name)
			}
			if seenActions[a.Name] {
				return nil, fmt.Errorf("%w: resource %q has duplicate action %q", ErrInvalidPayload, schema.Slug, a.Name)
			}
			seenActions[a.Name] = true
			if strings.TrimSpace(a.Label) == "" {
				return nil, fmt.Errorf("%w: resource %q action %q needs a label", ErrInvalidPayload, schema.Slug, a.Name)
			}
			if a.Handler == nil {
				return nil, fmt.Errorf("%w: resource %q action %q needs a handler", ErrInvalidPayload, schema.Slug, a.Name)
			}
			if a.Variant != "" && a.Variant != "default" && a.Variant != "destructive" && a.Variant != "outline" {
				return nil, fmt.Errorf("%w: resource %q action %q has unknown variant %q", ErrInvalidPayload, schema.Slug, a.Name, a.Variant)
			}
			roles := append([]string(nil), a.Roles...)
			if len(roles) == 0 {
				roles = append([]string(nil), c.writeRoles...)
			}
			for _, r := range roles {
				if r != "owner" && r != "admin" && r != "member" {
					return nil, fmt.Errorf("%w: resource %q action %q has unknown role %q", ErrInvalidPayload, schema.Slug, a.Name, r)
				}
			}
			c.actions = append(c.actions, compiledAction{action: a, roles: roles})
		}
	}
	return c, nil
}

func validateOptions(c *compiled, values map[string]any) error {
	for name, value := range values {
		if value == nil {
			continue
		}
		f := c.fields[name]
		if len(f.Options) == 0 || f.Type == fieldTypeMultiselect {
			continue
		}
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("%w: field %q must be a string", ErrInvalidPayload, name)
		}
		allowed := false
		for _, opt := range f.Options {
			if s == opt {
				allowed = true
				break
			}
		}
		if !allowed {
			return fmt.Errorf("%w: field %q must be one of %s", ErrInvalidPayload, name, strings.Join(f.Options, ", "))
		}
	}
	return nil
}

func rejectReadOnly(c *compiled, values map[string]any) error {
	for name := range values {
		if f, ok := c.fields[name]; ok && f.ReadOnly {
			return fmt.Errorf("%w: field %q is read-only", ErrInvalidPayload, name)
		}
	}
	return nil
}

func (c *compiled) publicSchema() Schema {
	out := c.schema
	out.Hooks = nil
	out.Fields = make([]Field, len(c.schema.Fields))
	for i, f := range c.schema.Fields {
		f.ListColumn = f.ListColumn || i < 4
		f.Filterable = c.filterable[f.Name]
		f.Sortable = c.sortable[f.Name]
		if f.Relation != nil {
			rel := *f.Relation
			f.Relation = &rel
		}
		out.Fields[i] = f
	}
	if len(c.schema.Actions) > 0 {
		out.Actions = make([]Action, len(c.schema.Actions))
		for i, a := range c.schema.Actions {
			a.Handler = nil
			if len(a.Roles) > 0 {
				a.Roles = append([]string(nil), a.Roles...)
			}
			out.Actions[i] = a
		}
	}
	return out
}
