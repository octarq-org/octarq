package codegen

import (
	"fmt"
	"os"
	"path/filepath"
)

func Generate(spec []byte, outDir string) ([]string, error) {
	if outDir == "" {
		return nil, fmt.Errorf("output directory is required")
	}
	doc, err := parseDocument(spec)
	if err != nil {
		return nil, err
	}
	rawNames, schemaNames := buildSchemaNameMap(doc)
	ops, err := collectOperations(doc)
	if err != nil {
		return nil, err
	}

	typesSrc, err := emitTypesTS(rawNames, schemaNames, doc, ops)
	if err != nil {
		return nil, err
	}
	schemasSrc, err := emitSchemasTS(rawNames, schemaNames, doc, ops)
	if err != nil {
		return nil, err
	}
	clientSrc := emitClientTS(ops)
	hooksSrc := emitHooksTS(ops)
	indexSrc := emitIndexTS()

	files := []struct {
		name    string
		content string
	}{
		{"types.ts", typesSrc},
		{"schemas.ts", schemasSrc},
		{"client.ts", clientSrc},
		{"hooks.ts", hooksSrc},
		{"index.ts", indexSrc},
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory %q: %w", outDir, err)
	}

	written := make([]string, 0, len(files))
	for _, f := range files {
		p := filepath.Join(outDir, f.name)
		if err := os.WriteFile(p, []byte(f.content), 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", p, err)
		}
		written = append(written, p)
	}
	return written, nil
}
