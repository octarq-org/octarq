package codegen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Document struct {
	OpenAPI    string               `json:"openapi"`
	Info       Info                 `json:"info"`
	Paths      map[string]*PathItem `json:"paths"`
	Components *Components          `json:"components"`
}

type Info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type Components struct {
	Schemas map[string]*Schema `json:"schemas"`
}

type PathItem struct {
	Parameters []*Parameter `json:"parameters"`
	Get        *Operation   `json:"get"`
	Head       *Operation   `json:"head"`
	Post       *Operation   `json:"post"`
	Put        *Operation   `json:"put"`
	Patch      *Operation   `json:"patch"`
	Delete     *Operation   `json:"delete"`
	Options    *Operation   `json:"options"`
}

type Operation struct {
	OperationID string               `json:"operationId"`
	Summary     string               `json:"summary"`
	Description string               `json:"description"`
	Deprecated  bool                 `json:"deprecated"`
	Parameters  []*Parameter         `json:"parameters"`
	RequestBody *RequestBody         `json:"requestBody"`
	Responses   map[string]*Response `json:"responses"`
}

type Parameter struct {
	Ref      string  `json:"$ref"`
	Name     string  `json:"name"`
	In       string  `json:"in"`
	Required bool    `json:"required"`
	Schema   *Schema `json:"schema"`
}

type RequestBody struct {
	Required bool                  `json:"required"`
	Content  map[string]*MediaType `json:"content"`
}

type Response struct {
	Description string                `json:"description"`
	Content     map[string]*MediaType `json:"content"`
}

type MediaType struct {
	Schema *Schema `json:"schema"`
}

type SchemaType struct {
	Values []string
}

func (st *SchemaType) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		st.Values = nil
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		st.Values = []string{s}
		return nil
	}
	if trimmed[0] == '[' {
		var arr []string
		if err := json.Unmarshal(trimmed, &arr); err != nil {
			return err
		}
		st.Values = arr
		return nil
	}
	return fmt.Errorf("schema type must be a string or array of strings, got %s", string(trimmed))
}

type AdditionalProperties struct {
	Present bool
	Allow   bool
	Schema  *Schema
}

func (ap *AdditionalProperties) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	ap.Present = true
	if bytes.Equal(trimmed, []byte("true")) {
		ap.Allow = true
		return nil
	}
	if bytes.Equal(trimmed, []byte("false")) {
		ap.Allow = false
		return nil
	}
	if trimmed[0] == '{' {
		var s Schema
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		ap.Allow = true
		ap.Schema = &s
		return nil
	}
	return fmt.Errorf("additionalProperties must be a boolean or schema object, got %s", string(trimmed))
}

type Schema struct {
	Ref                  string               `json:"$ref"`
	Type                 SchemaType           `json:"type"`
	Nullable             bool                 `json:"nullable"`
	Properties           map[string]*Schema   `json:"properties"`
	Required             []string             `json:"required"`
	AdditionalProperties AdditionalProperties `json:"additionalProperties"`
	Items                *Schema              `json:"items"`
	Enum                 []any                `json:"enum"`
	Const                any                  `json:"const"`
	HasConst             bool                 `json:"-"`
	AllOf                []*Schema            `json:"allOf"`
	OneOf                []*Schema            `json:"oneOf"`
	AnyOf                []*Schema            `json:"anyOf"`
	Description          string               `json:"description"`
	Title                string               `json:"title"`
	Format               string               `json:"format"`
	Default              any                  `json:"default"`
	Example              any                  `json:"example"`
	Examples             []any                `json:"examples"`
	ReadOnly             bool                 `json:"readOnly"`
	WriteOnly            bool                 `json:"writeOnly"`
	Deprecated           bool                 `json:"deprecated"`
}

func (s *Schema) UnmarshalJSON(data []byte) error {
	type rawSchema Schema
	var rs rawSchema
	if err := json.Unmarshal(data, &rs); err != nil {
		return err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	if _, ok := m["const"]; ok {
		rs.HasConst = true
	}
	*s = Schema(rs)
	return nil
}

func parseDocument(raw []byte) (*Document, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("empty OpenAPI specification")
	}
	var doc Document
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse OpenAPI JSON: %w", err)
	}
	ver := strings.TrimSpace(doc.OpenAPI)
	if ver == "" {
		return nil, fmt.Errorf("OpenAPI document missing required \"openapi\" version field")
	}
	if !strings.HasPrefix(ver, "3.") {
		return nil, fmt.Errorf("unsupported OpenAPI version %q (expected 3.0.x or 3.1.x)", ver)
	}
	if doc.Paths == nil {
		doc.Paths = map[string]*PathItem{}
	}
	if doc.Components == nil {
		doc.Components = &Components{Schemas: map[string]*Schema{}}
	}
	if doc.Components.Schemas == nil {
		doc.Components.Schemas = map[string]*Schema{}
	}
	return &doc, nil
}

type resolvedOp struct {
	Method          string
	Path            string
	FuncName        string
	HookName        string
	TypePrefix      string
	IsQuery         bool
	PathParams      []*Parameter
	QueryParams     []*Parameter
	HasBody         bool
	BodyRequired    bool
	BodySchema      *Schema
	BodyContentType string
	HasInput        bool
	InputRequired   bool
	RespKind        responseKind
	RespStatus      string
	RespSchema      *Schema
	InputTypeName   string
	OutputTypeName  string
	InputSchemaVar  string
	OutputSchemaVar string
	BodyTypeName    string
	BodySchemaVar   string
}

type responseKind int

const (
	respEmpty responseKind = iota
	respJSON
	respText
	respUnknown
)

func collectOperations(doc *Document) ([]resolvedOp, error) {
	paths := make([]string, 0, len(doc.Paths))
	for p := range doc.Paths {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var ops []resolvedOp
	usedFunc := map[string]int{}
	usedType := map[string]int{}

	for _, path := range paths {
		item := doc.Paths[path]
		if item == nil {
			continue
		}
		methods := []struct {
			name string
			op   *Operation
		}{
			{"DELETE", item.Delete},
			{"GET", item.Get},
			{"HEAD", item.Head},
			{"OPTIONS", item.Options},
			{"PATCH", item.Patch},
			{"POST", item.Post},
			{"PUT", item.Put},
		}
		for _, m := range methods {
			if m.op == nil {
				continue
			}
			ro, err := resolveOperation(path, m.name, item.Parameters, m.op, doc, usedFunc, usedType)
			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", m.name, path, err)
			}
			ops = append(ops, ro)
		}
	}
	return ops, nil
}

func resolveOperation(path, method string, itemParams []*Parameter, op *Operation, doc *Document, usedFunc, usedType map[string]int) (resolvedOp, error) {
	base := opBaseName(method, path, op.OperationID)
	funcName := uniqueIdent(base, usedFunc)
	typePrefix := uniqueIdent(toPascalCase(funcName), usedType)

	params, err := mergeParameters(itemParams, op.Parameters)
	if err != nil {
		return resolvedOp{}, err
	}
	var pathParams, queryParams []*Parameter
	for _, p := range params {
		switch p.In {
		case "path":
			pathParams = append(pathParams, p)
		case "query":
			queryParams = append(queryParams, p)
		}
	}
	sort.Slice(pathParams, func(i, j int) bool { return pathParams[i].Name < pathParams[j].Name })
	sort.Slice(queryParams, func(i, j int) bool { return queryParams[i].Name < queryParams[j].Name })

	ro := resolvedOp{
		Method:          method,
		Path:            path,
		FuncName:        funcName,
		HookName:        "use" + typePrefix,
		TypePrefix:      typePrefix,
		IsQuery:         method == "GET" || method == "HEAD",
		PathParams:      pathParams,
		QueryParams:     queryParams,
		InputTypeName:   typePrefix + "Input",
		OutputTypeName:  typePrefix + "Output",
		InputSchemaVar:  typePrefix + "InputSchema",
		OutputSchemaVar: typePrefix + "OutputSchema",
		BodyTypeName:    typePrefix + "Body",
		BodySchemaVar:   typePrefix + "BodySchema",
	}

	if op.RequestBody != nil && len(op.RequestBody.Content) > 0 {
		ct, mt := pickMediaType(op.RequestBody.Content)
		if mt != nil {
			ro.HasBody = true
			ro.BodyRequired = op.RequestBody.Required
			ro.BodyContentType = ct
			ro.BodySchema = mt.Schema
			if ro.BodySchema == nil {
				ro.BodySchema = &Schema{}
			}
		}
	}

	ro.HasInput = len(ro.PathParams) > 0 || len(ro.QueryParams) > 0 || ro.HasBody
	if len(ro.PathParams) > 0 {
		ro.InputRequired = true
	}
	for _, qp := range ro.QueryParams {
		if qp.Required {
			ro.InputRequired = true
			break
		}
	}
	if ro.HasBody && ro.BodyRequired {
		ro.InputRequired = true
	}

	status, resp := pickSuccessResponse(op.Responses)
	ro.RespStatus = status
	if resp == nil || status == "204" || status == "205" {
		ro.RespKind = respEmpty
	} else if len(resp.Content) == 0 {
		ro.RespKind = respEmpty
	} else {
		ct, mt := pickMediaType(resp.Content)
		switch {
		case isJSONMediaType(ct):
			ro.RespKind = respJSON
			if mt != nil && mt.Schema != nil {
				ro.RespSchema = mt.Schema
			} else {
				ro.RespSchema = &Schema{}
			}
		case strings.HasPrefix(strings.ToLower(ct), "text/"):
			ro.RespKind = respText
		default:
			ro.RespKind = respUnknown
		}
	}

	return ro, nil
}

func mergeParameters(itemParams, opParams []*Parameter) ([]*Parameter, error) {
	seen := map[string]*Parameter{}
	var order []string
	add := func(list []*Parameter) error {
		for _, p := range list {
			if p == nil {
				continue
			}
			if p.Ref != "" {
				return fmt.Errorf("unsupported parameter $ref %q", p.Ref)
			}
			key := p.In + ":" + p.Name
			if _, ok := seen[key]; !ok {
				order = append(order, key)
			}
			seen[key] = p
		}
		return nil
	}
	if err := add(itemParams); err != nil {
		return nil, err
	}
	if err := add(opParams); err != nil {
		return nil, err
	}
	out := make([]*Parameter, 0, len(order))
	for _, k := range order {
		out = append(out, seen[k])
	}
	return out, nil
}

func pickMediaType(content map[string]*MediaType) (string, *MediaType) {
	if mt, ok := content["application/json"]; ok {
		return "application/json", mt
	}
	keys := make([]string, 0, len(content))
	for k := range content {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if isJSONMediaType(k) {
			return k, content[k]
		}
	}
	for _, k := range keys {
		if strings.HasPrefix(strings.ToLower(k), "text/") {
			return k, content[k]
		}
	}
	if len(keys) > 0 {
		return keys[0], content[keys[0]]
	}
	return "", nil
}

func isJSONMediaType(ct string) bool {
	base := strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))
	return base == "application/json" || strings.HasSuffix(base, "+json")
}

func pickSuccessResponse(responses map[string]*Response) (string, *Response) {
	if len(responses) == 0 {
		return "", nil
	}
	codes := make([]string, 0, len(responses))
	for c := range responses {
		codes = append(codes, c)
	}
	sort.Strings(codes)
	for _, preferred := range []string{"200", "201", "202", "203", "204", "205"} {
		if r, ok := responses[preferred]; ok {
			return preferred, r
		}
	}
	for _, c := range codes {
		if strings.HasPrefix(c, "2") {
			return c, responses[c]
		}
	}
	if r, ok := responses["default"]; ok {
		return "default", r
	}
	return "", nil
}
