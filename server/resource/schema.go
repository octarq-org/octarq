package resource

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/octarq-org/octarq/server/ontology"
)

type Field struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	Label      string   `json:"label,omitempty"`
	Widget     string   `json:"widget,omitempty"`
	Required   bool     `json:"required,omitempty"`
	Unique     bool     `json:"unique,omitempty"`
	Indexed    bool     `json:"indexed,omitempty"`
	ListColumn bool     `json:"listColumn,omitempty"`
	Filterable bool     `json:"filterable,omitempty"`
	Sortable   bool     `json:"sortable,omitempty"`
	ReadOnly   bool     `json:"readOnly,omitempty"`
	Default    *string  `json:"default,omitempty"`
	Options    []string `json:"options,omitempty"`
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
}

type compiled struct {
	schema     Schema
	spec       ontology.Spec
	table      string
	fields     map[string]Field
	filterable map[string]bool
	sortable   map[string]bool
	searchable []string
	readRoles  []string
	writeRoles []string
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
	seen := map[string]bool{}
	out := make([]*compiled, 0, len(schemas))
	for _, schema := range schemas {
		c, err := compile(schema)
		if err != nil {
			return nil, err
		}
		if seen[c.schema.Slug] {
			return nil, fmt.Errorf("resource: duplicate resource slug %q", c.schema.Slug)
		}
		seen[c.schema.Slug] = true
		out = append(out, c)
	}
	return out, nil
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
		if f.Filterable {
			explicitFilter = true
		}
		if f.Sortable {
			explicitSort = true
		}
		fields[f.Name] = f
		spec.Fields = append(spec.Fields, ontology.Field{
			Name:       f.Name,
			Type:       ontology.FieldType(f.Type),
			Required:   f.Required,
			Unique:     f.Unique,
			Indexed:    f.Indexed,
			Default:    f.Default,
			Label:      f.Label,
			Widget:     ontology.Widget(f.Widget),
			ListColumn: f.ListColumn,
		})
	}
	if err := ontology.Validate(spec); err != nil {
		return nil, fmt.Errorf("resource: resource %q is invalid: %w", schema.Slug, err)
	}
	c := &compiled{
		schema:     schema,
		spec:       spec,
		table:      ontology.TableName(schema.Slug),
		fields:     fields,
		filterable: map[string]bool{},
		sortable:   map[string]bool{},
		searchable: make([]string, 0),
		readRoles:  append([]string(nil), schema.ReadRoles...),
		writeRoles: append([]string(nil), schema.WriteRoles...),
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
				return nil, fmt.Errorf("resource: resource %q read-only field %q cannot declare options", schema.Slug, f.Name)
			}
			if f.Required && f.Default == nil {
				return nil, fmt.Errorf("resource: resource %q read-only field %q cannot be required without a default", schema.Slug, f.Name)
			}
		}
		if len(f.Options) > 0 {
			if f.Type != string(ontology.TypeString) && f.Type != string(ontology.TypeText) {
				return nil, fmt.Errorf("resource: resource %q field %q options require a string or text type", schema.Slug, f.Name)
			}
			seenOpt := map[string]bool{}
			for _, opt := range f.Options {
				if strings.TrimSpace(opt) == "" {
					return nil, fmt.Errorf("resource: resource %q field %q has a blank option", schema.Slug, f.Name)
				}
				if seenOpt[opt] {
					return nil, fmt.Errorf("resource: resource %q field %q has a duplicate option %q", schema.Slug, f.Name, opt)
				}
				seenOpt[opt] = true
			}
		}
		kind := ontology.FieldType(f.Type)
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
				return nil, fmt.Errorf("resource: resource %q search field %q is not declared", schema.Slug, name)
			}
			if f.Type != string(ontology.TypeString) && f.Type != string(ontology.TypeText) {
				return nil, fmt.Errorf("resource: resource %q search field %q must be a string or text field", schema.Slug, name)
			}
			c.searchable = append(c.searchable, name)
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
		if len(f.Options) == 0 {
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
	out.Fields = make([]Field, len(c.schema.Fields))
	for i, f := range c.schema.Fields {
		f.ListColumn = f.ListColumn || i < 4
		f.Filterable = c.filterable[f.Name]
		f.Sortable = c.sortable[f.Name]
		out.Fields[i] = f
	}
	return out
}
