package archtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func renderNode(t *testing.T, fset *token.FileSet, node any) string {
	t.Helper()
	var buf bytes.Buffer
	if err := printer.Fprint(&buf, fset, node); err != nil {
		t.Fatalf("render Go API node: %v", err)
	}
	return buf.String()
}

func embeddedName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.Ident:
		return typed.Name
	case *ast.StarExpr:
		return embeddedName(typed.X)
	case *ast.IndexExpr:
		return embeddedName(typed.X)
	case *ast.IndexListExpr:
		return embeddedName(typed.X)
	case *ast.SelectorExpr:
		return typed.Sel.Name
	default:
		return ""
	}
}

func exportedField(field *ast.Field) bool {
	if len(field.Names) == 0 {
		return ast.IsExported(embeddedName(field.Type))
	}
	for _, name := range field.Names {
		if ast.IsExported(name.Name) {
			return true
		}
	}
	return false
}

func renderPublicType(t *testing.T, fset *token.FileSet, expr ast.Expr) string {
	t.Helper()
	switch typed := expr.(type) {
	case *ast.StructType:
		var parts []string
		if typed.Fields != nil {
			for _, field := range typed.Fields.List {
				if !exportedField(field) {
					continue
				}
				var names []string
				for _, name := range field.Names {
					if ast.IsExported(name.Name) {
						names = append(names, name.Name)
					}
				}
				part := strings.Join(names, ", ")
				if part != "" {
					part += " "
				}
				part += renderNode(t, fset, field.Type)
				if field.Tag != nil {
					part += " " + field.Tag.Value
				}
				parts = append(parts, part)
			}
		}
		return "struct { " + strings.Join(parts, "; ") + " }"
	case *ast.InterfaceType:
		var parts []string
		if typed.Methods != nil {
			for _, field := range typed.Methods.List {
				part := renderNode(t, fset, field.Type)
				if len(field.Names) > 0 {
					names := make([]string, 0, len(field.Names))
					for _, name := range field.Names {
						names = append(names, name.Name)
					}
					part = strings.Join(names, ", ") + " " + part
				}
				parts = append(parts, part)
			}
		}
		return "interface { " + strings.Join(parts, "; ") + " }"
	default:
		return renderNode(t, fset, expr)
	}
}

func receiverTypeName(expr ast.Expr) string {
	switch typed := expr.(type) {
	case *ast.StarExpr:
		return receiverTypeName(typed.X)
	case *ast.IndexExpr:
		return receiverTypeName(typed.X)
	case *ast.IndexListExpr:
		return receiverTypeName(typed.X)
	case *ast.Ident:
		return typed.Name
	case *ast.ParenExpr:
		return receiverTypeName(typed.X)
	default:
		return ""
	}
}

func renderFieldList(t *testing.T, fset *token.FileSet, fields *ast.FieldList) string {
	t.Helper()
	if fields == nil {
		return ""
	}
	var parts []string
	for _, field := range fields.List {
		var names []string
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
		part := renderNode(t, fset, field.Type)
		if len(names) > 0 {
			part = strings.Join(names, ", ") + " " + part
		}
		parts = append(parts, part)
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func pluginAPISurface(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read plugin package: %v", err)
	}
	surface := map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		for _, decl := range file.Decls {
			switch typed := decl.(type) {
			case *ast.FuncDecl:
				if !ast.IsExported(typed.Name.Name) {
					continue
				}
				key := "func " + typed.Name.Name
				signature := renderNode(t, fset, typed.Type)
				if typed.Recv != nil && len(typed.Recv.List) > 0 {
					recv := receiverTypeName(typed.Recv.List[0].Type)
					if !ast.IsExported(recv) {
						continue
					}
					key = "method " + recv + "." + typed.Name.Name
				}
				surface[key] = signature
			case *ast.GenDecl:
				for _, spec := range typed.Specs {
					switch typedSpec := spec.(type) {
					case *ast.TypeSpec:
						if !ast.IsExported(typedSpec.Name.Name) {
							continue
						}
						value := renderPublicType(t, fset, typedSpec.Type)
						if typedSpec.TypeParams != nil {
							value = renderFieldList(t, fset, typedSpec.TypeParams) + " " + value
						}
						if typedSpec.Assign.IsValid() {
							value = "= " + value
						}
						surface["type "+typedSpec.Name.Name] = value
					case *ast.ValueSpec:
						for i, name := range typedSpec.Names {
							if !ast.IsExported(name.Name) {
								continue
							}
							value := ""
							if typedSpec.Type != nil {
								value = renderNode(t, fset, typedSpec.Type)
							}
							if i < len(typedSpec.Values) {
								if value != "" {
									value += " = "
								}
								value += renderNode(t, fset, typedSpec.Values[i])
							}
							surface[typed.Tok.String()+" "+name.Name] = value
						}
					}
				}
			}
		}
	}
	return surface
}

func TestPublicAPIBaseline(t *testing.T) {
	server := findServerDir(t)
	baselinePath := filepath.Join(server, "internal", "archtest", "testdata", "public-api-baseline.json")
	packages := []string{"boot", "plugin", "resource", "testkit"}
	current := map[string]map[string]string{}
	for _, pkg := range packages {
		current[pkg] = pluginAPISurface(t, filepath.Join(server, pkg))
	}
	if os.Getenv("UPDATE_API_BASELINE") == "1" {
		encoded, err := json.MarshalIndent(current, "", "  ")
		if err != nil {
			t.Fatalf("encode baseline: %v", err)
		}
		encoded = append(encoded, '\n')
		if err := os.MkdirAll(filepath.Dir(baselinePath), 0o755); err != nil {
			t.Fatalf("create baseline dir: %v", err)
		}
		if err := os.WriteFile(baselinePath, encoded, 0o644); err != nil {
			t.Fatalf("write baseline: %v", err)
		}
		return
	}
	raw, err := os.ReadFile(baselinePath)
	if err != nil {
		t.Fatalf("read public API baseline: %v", err)
	}
	var baseline map[string]map[string]string
	if err := json.Unmarshal(raw, &baseline); err != nil {
		t.Fatalf("decode public API baseline: %v", err)
	}
	if reflect.DeepEqual(baseline, current) {
		return
	}
	var diffs []string
	for _, pkg := range packages {
		oldSurface := baseline[pkg]
		newSurface := current[pkg]
		if len(oldSurface) == 0 {
			diffs = append(diffs, fmt.Sprintf("+ added package server/%s", pkg))
		}
		for key, oldValue := range oldSurface {
			newValue, ok := newSurface[key]
			if !ok {
				diffs = append(diffs, fmt.Sprintf("- removed %s.%s: %s", pkg, key, oldValue))
			} else if newValue != oldValue {
				diffs = append(diffs, fmt.Sprintf("~ changed %s.%s:\n    old: %s\n    new: %s", pkg, key, oldValue, newValue))
			}
		}
		for key, newValue := range newSurface {
			if _, ok := oldSurface[key]; !ok {
				diffs = append(diffs, fmt.Sprintf("+ added %s.%s: %s", pkg, key, newValue))
			}
		}
	}
	sort.Strings(diffs)
	t.Fatalf("the public server API changed. Review each line as a SemVer contract change, then regenerate the baseline with UPDATE_API_BASELINE=1 go test ./internal/archtest -run TestPublicAPIBaseline -count=1:\n%s", strings.Join(diffs, "\n"))
}
