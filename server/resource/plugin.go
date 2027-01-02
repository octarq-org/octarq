package resource

import (
	"context"
	"errors"
	"fmt"

	"github.com/octarq-org/octarq/server/ontology"
	"github.com/octarq-org/octarq/server/plugin"
)

type Plugin struct {
	owner    string
	schemas  []Schema
	compiled []*compiled
	err      error
	ctx      *plugin.Context
}

var (
	_ plugin.Plugin    = (*Plugin)(nil)
	_ plugin.Describer = (*Plugin)(nil)
	_ plugin.Validator = (*Plugin)(nil)
)

func NewPlugin(owner string, schemas ...Schema) *Plugin {
	p := &Plugin{owner: owner, schemas: append([]Schema(nil), schemas...)}
	if !ownerPattern.MatchString(owner) {
		p.err = fmt.Errorf("%w: %q", ErrNoOwner, owner)
		return p
	}
	compiled, err := compileAll(schemas)
	if err != nil {
		p.err = err
		return p
	}
	p.compiled = compiled
	return p
}

func Models() []any { return ontology.Models() }

func (p *Plugin) Name() string { return p.owner }

func (p *Plugin) Describe() plugin.Info {
	return plugin.Info{
		Title:            p.owner,
		Description:      "Declarative resources with HTTP API, MCP tools, audit logs and schema metadata.",
		Category:         plugin.CategoryUtilities,
		EnabledByDefault: true,
	}
}

func (p *Plugin) Models() []any { return ontology.Models() }

func (p *Plugin) Validate(context.Context, plugin.Host) error {
	if p.err != nil {
		return p.err
	}
	if len(p.compiled) == 0 {
		return ErrNoSchemas
	}
	return nil
}

func (p *Plugin) Mount(_ plugin.Mux, ctx *plugin.Context) {
	if p.err != nil {
		return
	}
	if ctx == nil {
		p.err = errors.New("resource: plugin context is required")
		return
	}
	p.ctx = ctx
	if ctx.DB == nil {
		p.err = ErrNoDatabase
		return
	}
	specs := make([]ontology.Spec, 0, len(p.compiled))
	for _, c := range p.compiled {
		specs = append(specs, c.spec)
	}
	if err := ontology.Apply(context.Background(), ctx.DB, ctx.DB.Name(), specs); err != nil {
		p.err = err
		return
	}
	host := plugin.EnsureHost(ctx)
	services := make([]*service, 0, len(p.compiled))
	for _, c := range p.compiled {
		s := &service{owner: p.owner, c: c, db: ctx.DB, host: host}
		if err := s.register(ctx); err != nil {
			p.err = err
			return
		}
		services = append(services, s)
	}
	for _, s := range services {
		s.registerEvents()
	}
}

func Register(ctx *plugin.Context, owner string, schemas ...Schema) error {
	p := NewPlugin(owner, schemas...)
	if p.err != nil {
		return p.err
	}
	p.Mount(nil, ctx)
	return p.err
}
