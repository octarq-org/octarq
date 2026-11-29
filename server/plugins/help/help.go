package help

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humago"
	"github.com/octarq-org/octarq/server/plugin"
)

//go:embed docs
var docs embed.FS

var (
	_ plugin.Plugin       = (*Plugin)(nil)
	_ plugin.MenuProvider = (*Plugin)(nil)
	_ plugin.Describer    = (*Plugin)(nil)
	_ plugin.HelpDocsFS   = (*Plugin)(nil)
)

type renderCacheKey struct {
	orgID uint
	lang  string
	slug  string
	hash  string
}

type Plugin struct {
	pctx *plugin.Context
	host plugin.Host

	renderCache   *lruCache[renderCacheKey, string]
	searchIndexes *lruCache[searchCacheKey, *helpSearchIndex]
}

func (p *Plugin) Host() plugin.Host { return p.host }

func (p *Plugin) SetHost(h plugin.Host) { p.host = h }

func New() *Plugin {
	return &Plugin{
		renderCache:   newLRU[renderCacheKey, string](128),
		searchIndexes: newLRU[searchCacheKey, *helpSearchIndex](64),
	}
}

func (p *Plugin) Name() string { return "help" }

func (p *Plugin) Describe() plugin.Info {
	return plugin.Info{
		Title:       "Help",
		Description: "In-app documentation, versioned with the binary.",
		Core:        true,
	}
}

func (p *Plugin) Models() []any { return nil }

func (p *Plugin) Menus() []plugin.MenuItem {
	return []plugin.MenuItem{
		{ID: "help", Label: "Help", Path: "/help", Icon: "book", Category: "footer"},
	}
}

type DocMeta struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	Order       int      `json:"order"`
	Routes      []string `json:"routes,omitempty"`
	RouteKeys   []string `json:"routeKeys,omitempty"`
	Actions     []string `json:"actions,omitempty"`
}

func docRouteKeys(routes []string) []string {
	if len(routes) == 0 {
		return nil
	}
	keys := make([]string, 0, len(routes))
	for _, route := range routes {
		keys = append(keys, plugin.RouteKey(route))
	}
	return keys
}

type ListDocsInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListDocsInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListDocsOutput struct {
	Body []DocMeta
}

func (p *Plugin) listDocs(ctx context.Context, input *ListDocsInput) (*ListDocsOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable. Try again.")
	}
	r, _ := humago.Unwrap(input.Ctx)
	orgID := p.requestOrgID(r)
	lang := helpRequestLang(r)

	allDocs := p.getDocs(orgID, lang)
	out := make([]DocMeta, 0, len(allDocs))
	for _, d := range allDocs {
		out = append(out, DocMeta{
			Slug:        d.Slug,
			Title:       d.Title,
			Description: d.Description,
			Category:    d.Category,
			Order:       d.Order,
			Routes:      d.Routes,
			RouteKeys:   docRouteKeys(d.Routes),
			Actions:     d.Actions,
		})
	}
	return &ListDocsOutput{Body: out}, nil
}

type ListCategoriesInput struct {
	Ctx huma.Context `hidden:"true"`
}

func (i *ListCategoriesInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type ListCategoriesOutput struct {
	Body []plugin.HelpCategory
}

func (p *Plugin) listCategories(ctx context.Context, input *ListCategoriesInput) (*ListCategoriesOutput, error) {
	return &ListCategoriesOutput{Body: plugin.HelpCategories()}, nil
}

type GetDocInput struct {
	Ctx  huma.Context `hidden:"true"`
	Slug string       `path:"slug"`
}

func (i *GetDocInput) Resolve(ctx huma.Context) []error {
	i.Ctx = ctx
	return nil
}

type GetDocOutput struct {
	ETag   string `header:"ETag"`
	Status int
	Body   struct {
		Title string `json:"title"`
		HTML  string `json:"html"`
	}
}

func (p *Plugin) getDoc(ctx context.Context, input *GetDocInput) (*GetDocOutput, error) {
	if input.Ctx == nil {
		return nil, huma.Error500InternalServerError("Request context is unavailable. Try again.")
	}
	r, _ := humago.Unwrap(input.Ctx)
	orgID := p.requestOrgID(r)
	lang := helpRequestLang(r)

	allDocs := p.getDocs(orgID, lang)
	var found *plugin.HelpDoc
	for i := range allDocs {
		if allDocs[i].Slug == input.Slug {
			found = &allDocs[i]
			break
		}
	}
	if found == nil {
		return nil, huma.Error404NotFound("Documentation article not found")
	}

	substituted := substituteHelpPlaceholders(found.Markdown, lang, p.placeholderValues(orgID))
	hash := helpContentHash(found.Title, substituted)
	etag := `"` + hash + `"`

	out := &GetDocOutput{ETag: etag, Status: http.StatusOK}
	out.Body.Title = found.Title

	if r != nil && etagMatches(r.Header.Get("If-None-Match"), etag) {
		out.Status = http.StatusNotModified
		return out, nil
	}

	key := renderCacheKey{orgID: orgID, lang: lang, slug: found.Slug, hash: hash}
	if rendered, ok := p.renderCache.Get(key); ok {
		out.Body.HTML = rendered
		return out, nil
	}

	rendered, err := renderMarkdown(substituted)
	if err != nil {
		return nil, huma.Error500InternalServerError("Could not render documentation content. Try again.")
	}
	p.renderCache.Put(key, rendered)
	out.Body.HTML = rendered
	return out, nil
}

func helpContentHash(title, source string) string {
	sum := sha256.Sum256([]byte(title + "\x00" + source))
	return hex.EncodeToString(sum[:])
}

func etagMatches(header, etag string) bool {
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if part == "*" {
			return true
		}
		if strings.TrimPrefix(part, "W/") == etag {
			return true
		}
	}
	return false
}

var docsFSCache sync.Map

func pluginDocs(pl plugin.Plugin) []plugin.HelpDoc {
	var docs []plugin.HelpDoc
	if fp, ok := pl.(plugin.HelpDocsFS); ok {
		if cached, hit := docsFSCache.Load(pl); hit {
			docs = append(docs, cached.([]plugin.HelpDoc)...)
		} else {
			loaded := plugin.LoadHelpDocs(fp.HelpDocsFS())
			docsFSCache.Store(pl, loaded)
			docs = append(docs, loaded...)
		}
	}
	if hp, ok := pl.(plugin.HelpProvider); ok {
		docs = append(docs, hp.HelpDocs()...)
	}
	return docs
}

func (p *Plugin) getDocs(orgID uint, lang string) []plugin.HelpDoc {
	if p == nil || p.pctx == nil || p.pctx.ActivePlugins == nil || p.pctx.PluginActive == nil {
		return nil
	}
	var docs []plugin.HelpDoc
	slugs := make(map[string]string)

	for _, pl := range p.pctx.ActivePlugins() {
		if !p.pctx.PluginActive(orgID, pl) {
			continue
		}
		contributed := pluginDocs(pl)
		if len(contributed) > 0 {
			var category string
			if desc, ok := pl.(plugin.Describer); ok {
				category = desc.Describe().Category
			}
			for _, d := range contributed {
				d.FillDefaults(pl.Name(), category)
				if d.Feature != "" && (p.pctx.FeatureActive == nil || !p.pctx.FeatureActive(orgID, d.Feature)) {
					continue
				}
				if owner, exists := slugs[d.Slug]; exists {
					slog.Warn("help: plugin shadows a slug already claimed", "plugin", pl.Name(), "slug", d.Slug, "owner", owner)
					d.Slug = pl.Name() + "-" + d.Slug
				}
				slugs[d.Slug] = pl.Name()

				if lang != "" {
					var matchedKey string
					if _, ok := d.Translations[lang]; ok {
						matchedKey = lang
					} else if idx := strings.Index(lang, "-"); idx != -1 {
						subtag := lang[:idx]
						if _, ok := d.Translations[subtag]; ok {
							matchedKey = subtag
						}
					}

					if matchedKey != "" {
						tr := d.Translations[matchedKey]
						if tr.Title != "" {
							d.Title = tr.Title
						}
						if tr.Description != "" {
							d.Description = tr.Description
						}
						if tr.Category != "" {
							d.Category = tr.Category
						}
						if tr.Markdown != "" {
							d.Markdown = tr.Markdown
						}
					}
				}

				docs = append(docs, d)
			}
		}
	}

	sort.Slice(docs, func(i, j int) bool {
		return plugin.CompareHelpDocs(docs[i], docs[j])
	})

	return docs
}

func (p *Plugin) HelpDocsFS() fs.FS { return docs }

func (p *Plugin) Mount(mux plugin.Mux, ctx *plugin.Context) {
	p.pctx = ctx
	if ctx != nil && ctx.Host != nil {
		p.host = ctx.Host
	}
	if p.renderCache == nil {
		p.renderCache = newLRU[renderCacheKey, string](128)
	}
	if p.searchIndexes == nil {
		p.searchIndexes = newLRU[searchCacheKey, *helpSearchIndex](64)
	}
	api := ctx.Huma
	if api == nil {
		return
	}
	huma.Register(api, huma.Operation{
		OperationID: "searchHelpDocs",
		Method:      "GET",
		Path:        "/api/help/search",
		Summary:     "Search help docs",
		Tags:        []string{"Help"},
	}, p.searchDocs)
	huma.Register(api, huma.Operation{
		OperationID: "listHelpDocs",
		Method:      "GET",
		Path:        "/api/help/docs",
		Summary:     "List help docs",
		Tags:        []string{"Help"},
	}, p.listDocs)
	huma.Register(api, huma.Operation{
		OperationID: "listHelpCategories",
		Method:      "GET",
		Path:        "/api/help/categories",
		Summary:     "List help categories",
		Tags:        []string{"Help"},
	}, p.listCategories)
	huma.Register(api, huma.Operation{
		OperationID: "getHelpDoc",
		Method:      "GET",
		Path:        "/api/help/docs/{slug}",
		Summary:     "Get help doc",
		Tags:        []string{"Help"},
	}, p.getDoc)
}
