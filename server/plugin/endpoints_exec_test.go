package plugin_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/octarq-org/octarq/server/plugin"
)

func TestEndpointSpec_RegisterHTTP_RejectsInvalid(t *testing.T) {
	okHandler := func(ctx context.Context, input echoIn) (*echoOut, error) {
		return &echoOut{Reply: "ok"}, nil
	}

	_, api := newHumaAPI()

	for _, tc := range []struct {
		name    string
		spec    plugin.EndpointSpec[echoIn, echoOut]
		wantErr bool
	}{
		{"invalid path", plugin.EndpointSpec[echoIn, echoOut]{Name: "invalid", Path: "/foo"}, true},
		{"empty name", plugin.EndpointSpec[echoIn, echoOut]{Name: "", Path: "/api/test"}, true},
		{"valid", plugin.EndpointSpec[echoIn, echoOut]{Name: "valid", Path: "/api/test-valid", Handler: okHandler}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.spec.RegisterHTTP(api, plugin.HTTPOptions{}); (err != nil) != tc.wantErr {
				t.Errorf("RegisterHTTP() = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}

	specInvalid := plugin.EndpointSpec[echoIn, echoOut]{Name: "invalid", Path: "/foo"}
	if err := specInvalid.RegisterHTTP(nil, plugin.HTTPOptions{}); err != nil {
		t.Errorf("expected nil error when api is nil, got: %v", err)
	}
}

func TestEndpointSpec_RegisterMCP_RiskSuffix(t *testing.T) {
	ctx := context.Background()

	testCases := []struct {
		name           string
		spec           plugin.EndpointSpec[echoIn, echoOut]
		expectedSuffix string
		expectedDesc   string
	}{
		{
			name: "Inferred GET read",
			spec: plugin.EndpointSpec[echoIn, echoOut]{
				Name:        "get_data",
				Description: "Fetches information",
				Method:      "GET",
				ExposeMCP:   true,
				Handler:     func(ctx context.Context, in echoIn) (*echoOut, error) { return &echoOut{}, nil },
			},
			expectedDesc: "Fetches information [risk: read]",
		},
		{
			name: "Inferred POST write",
			spec: plugin.EndpointSpec[echoIn, echoOut]{
				Name:        "create_data",
				Description: "Creates a resource",
				Method:      "POST",
				ExposeMCP:   true,
				Handler:     func(ctx context.Context, in echoIn) (*echoOut, error) { return &echoOut{}, nil },
			},
			expectedDesc: "Creates a resource [risk: write]",
		},
		{
			name: "Destructive with approval",
			spec: plugin.EndpointSpec[echoIn, echoOut]{
				Name:            "delete_all",
				Description:     "Deletes all resources",
				Method:          "DELETE",
				RiskLevel:       plugin.RiskLevelDestructive,
				RequireApproval: true,
				ExposeMCP:       true,
				Handler:         func(ctx context.Context, in echoIn) (*echoOut, error) { return &echoOut{}, nil },
			},
			expectedDesc: "Deletes all resources [risk: destructive, approval required]",
		},
		{
			name: "Write with approval required",
			spec: plugin.EndpointSpec[echoIn, echoOut]{
				Name:            "update_critical",
				Summary:         "Updates critical settings",
				Method:          "PUT",
				RequireApproval: true,
				ExposeMCP:       true,
				Handler:         func(ctx context.Context, in echoIn) (*echoOut, error) { return &echoOut{}, nil },
			},
			expectedDesc: "Updates critical settings [risk: write, approval required]",
		},
		{
			name: "Empty desc and summary",
			spec: plugin.EndpointSpec[echoIn, echoOut]{
				Name:      "bare_tool",
				Method:    "POST",
				ExposeMCP: true,
				Handler:   func(ctx context.Context, in echoIn) (*echoOut, error) { return &echoOut{}, nil },
			},
			expectedDesc: "[risk: write]",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cSession := withMCPClient(t, ctx, tc.spec.RegisterMCP)

			toolsRes, err := cSession.ListTools(ctx, nil)
			if err != nil {
				t.Fatalf("ListTools: %v", err)
			}

			var foundTool *mcp.Tool
			for _, tool := range toolsRes.Tools {
				if tool.Name == tc.spec.Name {
					foundTool = tool
					break
				}
			}
			if foundTool == nil { //nolint:staticcheck // SA5011 false positive: t.Fatalf above is noreturn
				t.Fatalf("tool %q not registered", tc.spec.Name)
				return
			}
			if foundTool.Description != tc.expectedDesc { //nolint:staticcheck // SA5011 false positive: t.Fatalf above is noreturn
				t.Errorf("tool description = %q, expected %q", foundTool.Description, tc.expectedDesc)
			}
		})
	}
}

func TestEndpointSpec_RegisterHTTP_And_MCP_Execution(t *testing.T) {
	specPost := plugin.EndpointSpec[echoIn, echoOut]{
		Name:        "post_echo",
		Method:      "POST",
		Path:        "/api/post-echo",
		RequireAuth: true,
		RequireRole: []string{"admin"},
		ExposeMCP:   true,
		Handler: func(ctx context.Context, input echoIn) (*echoOut, error) {
			if input.Message == "ae" {
				return nil, plugin.NewAgentError(400, "BAD_MSG", "bad msg", "fix it", false)
			}
			if input.Message == "err" {
				return nil, errors.New("internal err")
			}
			if input.Message == "nil" {
				return nil, nil
			}
			return &echoOut{Reply: "post:" + input.Message}, nil
		},
	}

	type queryIn struct {
		Message string `query:"message" json:"message"`
	}

	specGet := plugin.EndpointSpec[queryIn, echoOut]{
		Name:        "get_echo",
		Method:      "GET",
		Path:        "/api/get-echo",
		RequireAuth: true,
		RequireRole: []string{"admin"},
		ExposeMCP:   true,
		Handler: func(ctx context.Context, input queryIn) (*echoOut, error) {
			if input.Message == "ae" {
				return nil, plugin.NewAgentError(403, "FORBIDDEN_GET", "forbidden", "", false)
			}
			if input.Message == "err" {
				return nil, errors.New("get err")
			}
			if input.Message == "nil" {
				return nil, nil
			}
			return &echoOut{Reply: "get:" + input.Message}, nil
		},
	}

	router, api := newHumaAPI()

	opts := plugin.HTTPOptions{
		RequireAuth: func(ctx context.Context) (uint, error) {
			return 1, nil
		},
		RequireRole: func(ctx context.Context, roles []string) error {
			return nil
		},
	}

	if err := specPost.RegisterHTTP(api, opts); err != nil {
		t.Fatalf("RegisterHTTP POST failed: %v", err)
	}
	if err := specGet.RegisterHTTP(api, opts); err != nil {
		t.Fatalf("RegisterHTTP GET failed: %v", err)
	}

	for _, tc := range []struct {
		name    string
		method  string
		target  string
		payload any
		want    int
	}{
		{"POST ok", "POST", "/api/post-echo", map[string]any{"message": "hello"}, http.StatusOK},
		{"POST AgentError", "POST", "/api/post-echo", map[string]any{"message": "ae"}, http.StatusBadRequest},
		{"POST nil output", "POST", "/api/post-echo", map[string]any{"message": "nil"}, http.StatusOK},
		{"GET ok", "GET", "/api/get-echo?message=hello", nil, http.StatusOK},
		{"GET AgentError", "GET", "/api/get-echo?message=ae", nil, http.StatusForbidden},
		{"GET nil output", "GET", "/api/get-echo?message=nil", nil, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := serveJSON(t, router, tc.method, tc.target, tc.payload)
			if w.Code != tc.want {
				t.Errorf("%s %s = %d, want %d: %s", tc.method, tc.target, w.Code, tc.want, w.Body.String())
			}
		})
	}

	ctx := context.Background()
	cSes := withMCPClient(t, ctx, specPost.RegisterMCP)

	callRes, err := cSes.CallTool(ctx, &mcp.CallToolParams{
		Name:      "post_echo",
		Arguments: map[string]any{"message": "mcp-msg"},
	})
	if err != nil {
		t.Fatalf("CallTool failed: %v", err)
	}
	if len(callRes.Content) == 0 {
		t.Fatalf("CallTool returned empty content")
	}
}
