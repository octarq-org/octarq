package scaffold

import (
	"embed"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed all:app_templates
var appTemplatesFS embed.FS

type AppOptions struct {
	Name    string
	Dir     string
	Module  string
	Version string
	Force   bool
}

type appTemplateData struct {
	Name          string
	Title         string
	Module        string
	OctarqVersion string
}

func resolveApp(o AppOptions) (AppOptions, appTemplateData, error) {
	name := strings.TrimSpace(o.Name)
	if !nameRE.MatchString(name) {
		return o, appTemplateData{}, fmt.Errorf("invalid app name %q: use lowercase letters, digits and dashes, starting with a letter", o.Name)
	}
	o.Name = name
	if o.Dir == "" {
		o.Dir = name
	}
	if o.Module == "" {
		o.Module = "github.com/you/" + name
	}
	if o.Version == "" {
		o.Version = DefaultOctarqVersion
	}
	td := appTemplateData{
		Name:          name,
		Title:         title(name),
		Module:        o.Module,
		OctarqVersion: o.Version,
	}
	return o, td, nil
}

func GenerateApp(o AppOptions) ([]string, error) {
	o, td, err := resolveApp(o)
	if err != nil {
		return nil, err
	}

	if entries, err := os.ReadDir(o.Dir); err == nil && len(entries) > 0 && !o.Force {
		return nil, fmt.Errorf("output directory %q is not empty (use --force to overwrite)", o.Dir)
	}

	var created []string
	err = fs.WalkDir(appTemplatesFS, "app_templates", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(path, "app_templates/")
		rel = strings.TrimSuffix(rel, ".tmpl")

		raw, err := appTemplatesFS.ReadFile(path)
		if err != nil {
			return err
		}
		tmpl, err := template.New(rel).Parse(string(raw))
		if err != nil {
			return fmt.Errorf("parsing template %s: %w", path, err)
		}
		var buf strings.Builder
		if err := tmpl.Execute(&buf, td); err != nil {
			return fmt.Errorf("rendering template %s: %w", path, err)
		}

		rendered := []byte(buf.String())
		if strings.HasSuffix(rel, ".go") {
			formatted, err := format.Source(rendered)
			if err != nil {
				return fmt.Errorf("formatting template %s: %w", path, err)
			}
			rendered = formatted
		}

		outPath := filepath.Join(o.Dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(outPath, rendered, 0o644); err != nil {
			return err
		}
		created = append(created, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}
