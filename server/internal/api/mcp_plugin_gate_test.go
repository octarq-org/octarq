package api

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/octarq-org/octarq/server/internal/endpoint"
	"github.com/octarq-org/octarq/server/internal/models"
	"github.com/octarq-org/octarq/server/plugin"
)

type gateMCPPlugin struct{}

func (p *gateMCPPlugin) Name() string                      { return "gatetool" }
func (p *gateMCPPlugin) Models() []any                     { return nil }
func (p *gateMCPPlugin) Mount(plugin.Mux, *plugin.Context) {}
func (p *gateMCPPlugin) Describe() plugin.Info {
	return plugin.Info{Title: "Gate Tool", EnabledByDefault: true}
}
func (p *gateMCPPlugin) MCPTier() string { return "" }
func (p *gateMCPPlugin) RegisterMCP(srv *mcp.Server) {
	plugin.AddMCPTool(srv, "gatetool", &mcp.Tool{
		Name:        "gatetool__ping",
		Description: "Answer with pong.",
	}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "pong"}}}, nil, nil
	})
}

func mcpToolNames(t *testing.T, endpoint string) []string {
	t.Helper()
	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "gate-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             endpoint,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()
	res, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	names := make([]string, 0, len(res.Tools))
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func TestMCPToolsFollowTheFeatureToggle(t *testing.T) {
	h, _, db := newTestHandlerRaw(t)
	h.SetPlugins([]plugin.Plugin{&gateMCPPlugin{}})

	token := "oct_" + strings.Repeat("a", 40)
	if err := db.Create(&models.Token{
		OrgID: 1, Name: "gate", Hash: models.HashToken(token), Prefix: "oct_gate",
	}).Error; err != nil {
		t.Fatalf("seed token: %v", err)
	}

	ts := httptest.NewServer(h.mcpStreamHandler())
	defer ts.Close()
	endpoint := ts.URL + "?token=" + token

	if names := mcpToolNames(t, endpoint); !containsName(names, "gatetool__ping") {
		t.Fatalf("tools while enabled = %v, want gatetool__ping", names)
	}

	must(t, db.Create(&models.PluginSetting{OrgID: 1, Plugin: "gatetool", Enabled: false}).Error)
	if names := mcpToolNames(t, endpoint); containsName(names, "gatetool__ping") {
		t.Fatalf("tools while disabled = %v, want no gatetool__ping", names)
	}

	if err := db.Create(&models.Token{
		OrgID: 2, Name: "gate2", Hash: models.HashToken("oct_" + strings.Repeat("b", 40)), Prefix: "oct_gat2",
	}).Error; err != nil {
		t.Fatalf("seed second token: %v", err)
	}
	other := ts.URL + "?token=oct_" + strings.Repeat("b", 40)
	if names := mcpToolNames(t, other); !containsName(names, "gatetool__ping") {
		t.Fatalf("workspace 2 tools = %v, want the default-on tool", names)
	}
}

func containsName(names []string, want string) bool {
	for _, n := range names {
		if n == want {
			return true
		}
	}
	return false
}

type endpointEchoOutput struct {
	Message string `json:"message"`
}

func TestMCPHTTPExposesRegisteredEndpointTools(t *testing.T) {
	h, _, db := newTestHandlerRaw(t)
	engine := endpoint.NewEngine()
	if err := engine.Register(plugin.EndpointSpec[struct{}, endpointEchoOutput]{
		Name:        "endpoint_echo",
		MCPToolName: "endpoint_echo_tool",
		Summary:     "Echo endpoint tool",
		Description: "Answer with pong.",
		Method:      "POST",
		Path:        "/api/endpoint/echo",
		RequireAuth: true,
		RiskLevel:   plugin.RiskLevelRead,
		ExposeMCP:   true,
		Handler: func(context.Context, struct{}) (*endpointEchoOutput, error) {
			return &endpointEchoOutput{Message: "pong"}, nil
		},
	}); err != nil {
		t.Fatalf("register endpoint: %v", err)
	}
	h.SetEndpointSource(engine)

	token := "oct_" + strings.Repeat("c", 40)
	if err := db.Create(&models.Token{
		OrgID: 1, Name: "endpoint-gate", Hash: models.HashToken(token), Prefix: "oct_endp",
	}).Error; err != nil {
		t.Fatalf("seed token: %v", err)
	}

	ts := httptest.NewServer(h.mcpStreamHandler())
	defer ts.Close()
	endpointURL := ts.URL + "?token=" + token

	ctx := context.Background()
	client := mcp.NewClient(&mcp.Implementation{Name: "endpoint-test", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             endpointURL,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	toolsRes, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	found := false
	for _, tool := range toolsRes.Tools {
		if tool.Name == "endpoint_echo_tool" {
			found = true
		}
	}
	if !found {
		t.Fatalf("tools = %v, want endpoint_echo_tool", toolsRes.Tools)
	}

	callRes, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name:      "endpoint_echo_tool",
		Arguments: map[string]any{},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if callRes.IsError {
		t.Fatalf("CallTool returned error: %+v", callRes.Content)
	}
	if len(callRes.Content) == 0 {
		t.Fatalf("CallTool returned no content")
	}
	text, ok := callRes.Content[0].(*mcp.TextContent)
	if !ok || !strings.Contains(text.Text, "pong") {
		t.Fatalf("CallTool content = %#v, want pong", callRes.Content)
	}
}
