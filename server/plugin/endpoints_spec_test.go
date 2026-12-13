package plugin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/octarq-org/octarq/server/plugin"
)

type echoIn struct {
	Message string `json:"message"`
}

type echoOut struct {
	Reply string `json:"reply"`
}

func TestEndpointSpec_Execute(t *testing.T) {
	spec := plugin.EndpointSpec[echoIn, echoOut]{
		Name:        "echo",
		Summary:     "Echoes a message",
		Description: "Returns the input message in reply field",
		Method:      "POST",
		Path:        "/api/echo",
		RequireAuth: true,
		RequireRole: []string{"admin"},
		ExposeMCP:   true,
		Handler: func(ctx context.Context, input echoIn) (*echoOut, error) {
			if input.Message == "fail" {
				return nil, errors.New("forced failure")
			}
			return &echoOut{Reply: "echo: " + input.Message}, nil
		},
	}

	if spec.EndpointName() != "echo" {
		t.Errorf("expected Name 'echo', got %q", spec.EndpointName())
	}
	if spec.EndpointMethod() != "POST" {
		t.Errorf("expected Method 'POST', got %q", spec.EndpointMethod())
	}
	if spec.EndpointPath() != "/api/echo" {
		t.Errorf("expected Path '/api/echo', got %q", spec.EndpointPath())
	}
	if !spec.EndpointRequireAuth() {
		t.Errorf("expected RequireAuth true")
	}
	if len(spec.EndpointRequireRole()) != 1 || spec.EndpointRequireRole()[0] != "admin" {
		t.Errorf("expected RequireRole ['admin'], got %v", spec.EndpointRequireRole())
	}
	if !spec.EndpointExposeMCP() {
		t.Errorf("expected ExposeMCP true")
	}
	if spec.EndpointRequireApproval() {
		t.Errorf("expected RequireApproval false by default")
	}

	res, err := spec.Execute(context.Background(), echoIn{Message: "hello"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out, ok := res.(*echoOut)
	if !ok || out.Reply != "echo: hello" {
		t.Fatalf("expected 'echo: hello', got %+v", res)
	}

	resPtr, err := spec.Execute(context.Background(), &echoIn{Message: "ptr"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	outPtr, ok := resPtr.(*echoOut)
	if !ok || outPtr.Reply != "echo: ptr" {
		t.Fatalf("expected 'echo: ptr', got %+v", resPtr)
	}

	_, err = spec.Execute(context.Background(), echoIn{Message: "fail"})
	if err == nil || err.Error() != "forced failure" {
		t.Fatalf("expected 'forced failure' error, got %v", err)
	}

	_, err = spec.Execute(context.Background(), 12345)
	if err == nil {
		t.Fatalf("expected error for incompatible input type")
		return
	}
}

func TestRegisterEndpoint_NilContext(t *testing.T) {
	spec := plugin.EndpointSpec[echoIn, echoOut]{
		Name: "echo",
	}
	if err := plugin.RegisterEndpoint[echoIn, echoOut](nil, spec); err != nil {
		t.Errorf("expected nil error on nil context, got %v", err)
	}

	ctx := &plugin.Context{}
	if err := plugin.RegisterEndpoint(ctx, spec); err != nil {
		t.Errorf("expected nil error on uninitialized RegisterEndpoint, got %v", err)
	}

	var registered any
	ctx.RegisterEndpoint = func(s any) error {
		registered = s
		return nil
	}
	if err := plugin.RegisterEndpoint(ctx, spec); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if registered == nil {
		t.Errorf("expected spec to be passed to RegisterEndpoint")
	}
}

func TestEndpointSpec_Validate(t *testing.T) {
	for _, tc := range []struct {
		name         string
		endpointName string
		path         string
		wantErr      bool
	}{
		{"valid endpoint", "valid_endpoint", "/api/links", false},
		{"bare api", "bare_api", "/api", false},
		{"empty name", "", "/api/links", true},
		{"invalid path", "invalid_path", "/foo", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := plugin.EndpointSpec[echoIn, echoOut]{Name: tc.endpointName, Path: tc.path}
			err := spec.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestDefaultRiskLevel(t *testing.T) {
	tests := []struct {
		method   string
		expected string
	}{
		{"GET", plugin.RiskLevelRead},
		{"get", plugin.RiskLevelRead},
		{"HEAD", plugin.RiskLevelRead},
		{"head", plugin.RiskLevelRead},
		{"POST", plugin.RiskLevelWrite},
		{"post", plugin.RiskLevelWrite},
		{"PUT", plugin.RiskLevelWrite},
		{"put", plugin.RiskLevelWrite},
		{"PATCH", plugin.RiskLevelWrite},
		{"patch", plugin.RiskLevelWrite},
		{"DELETE", plugin.RiskLevelWrite},
		{"delete", plugin.RiskLevelWrite},
		{"", plugin.RiskLevelWrite},
		{"OPTIONS", plugin.RiskLevelWrite},
		{"UNKNOWN", plugin.RiskLevelWrite},
	}

	for _, tc := range tests {
		got := plugin.DefaultRiskLevel(tc.method)
		if got != tc.expected {
			t.Errorf("DefaultRiskLevel(%q) = %q, expected %q", tc.method, got, tc.expected)
		}
	}
}

func TestEndpointSpec_EffectiveRisk(t *testing.T) {
	for _, tc := range []struct {
		name      string
		method    string
		riskLevel string
		want      string
	}{
		{"GET is read", "GET", "", plugin.RiskLevelRead},
		{"POST is write", "POST", "", plugin.RiskLevelWrite},
		{"empty method defaults to write", "", "", plugin.RiskLevelWrite},
		{"DELETE is write", "DELETE", "", plugin.RiskLevelWrite},
		{"explicit read on POST", "POST", plugin.RiskLevelRead, plugin.RiskLevelRead},
		{"explicit write on GET", "GET", plugin.RiskLevelWrite, plugin.RiskLevelWrite},
		{"explicit destructive on DELETE", "DELETE", plugin.RiskLevelDestructive, plugin.RiskLevelDestructive},
		{"invalid risk yields empty", "POST", "dangerous", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := plugin.EndpointSpec[echoIn, echoOut]{Method: tc.method, RiskLevel: tc.riskLevel}
			if got := spec.EffectiveRisk(); got != tc.want {
				t.Errorf("EffectiveRisk() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRegisterEndpoint_RiskValidation(t *testing.T) {
	ctx := &plugin.Context{
		RegisterEndpoint: func(spec any) error { return nil },
	}

	for _, tc := range []struct {
		name    string
		spec    plugin.EndpointSpec[echoIn, echoOut]
		wantErr bool
	}{
		{
			name: "default risk",
			spec: plugin.EndpointSpec[echoIn, echoOut]{Name: "default_risk", Method: "POST", Path: "/api/default"},
		},
		{
			name: "explicit read",
			spec: plugin.EndpointSpec[echoIn, echoOut]{Name: "valid_read", Method: "POST", Path: "/api/read", RiskLevel: plugin.RiskLevelRead},
		},
		{
			name: "explicit write",
			spec: plugin.EndpointSpec[echoIn, echoOut]{Name: "valid_write", Method: "POST", Path: "/api/write", RiskLevel: plugin.RiskLevelWrite},
		},
		{
			name: "destructive with approval",
			spec: plugin.EndpointSpec[echoIn, echoOut]{Name: "destroy_all", Method: "DELETE", Path: "/api/all", RiskLevel: plugin.RiskLevelDestructive, RequireApproval: true},
		},
		{
			name:    "invalid risk",
			spec:    plugin.EndpointSpec[echoIn, echoOut]{Name: "invalid_risk", Method: "POST", Path: "/api/invalid", RiskLevel: "super-risky"},
			wantErr: true,
		},
		{
			name:    "destructive without approval",
			spec:    plugin.EndpointSpec[echoIn, echoOut]{Name: "destroy_no_approval", Method: "DELETE", Path: "/api/danger", RiskLevel: plugin.RiskLevelDestructive},
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := plugin.RegisterEndpoint(ctx, tc.spec); (err != nil) != tc.wantErr {
				t.Errorf("RegisterEndpoint() = %v, wantErr %v", err, tc.wantErr)
			}
			if tc.wantErr {
				if err := plugin.RegisterEndpoint[echoIn, echoOut](nil, tc.spec); err == nil {
					t.Errorf("RegisterEndpoint(nil) = nil, want the risk error")
				}
			}
		})
	}
}

func TestEndpointSpec_EndpointRequireApproval(t *testing.T) {
	specFalse := plugin.EndpointSpec[echoIn, echoOut]{
		RequireApproval: false,
	}
	if specFalse.EndpointRequireApproval() != false {
		t.Errorf("expected false, got true")
	}

	specTrue := plugin.EndpointSpec[echoIn, echoOut]{
		RequireApproval: true,
	}
	if specTrue.EndpointRequireApproval() != true {
		t.Errorf("expected true, got false")
	}

	var ep plugin.Endpoint = specTrue
	if !ep.EndpointRequireApproval() {
		t.Errorf("expected Endpoint interface to return true for EndpointRequireApproval")
	}
}

func TestEndpointSpec_SpecAndExecuteAgentJSON(t *testing.T) {
	spec := plugin.EndpointSpec[echoIn, echoOut]{
		Name: "agent_echo",
		Handler: func(ctx context.Context, input echoIn) (*echoOut, error) {
			if input.Message == "err" {
				return nil, errors.New("echo failure")
			}
			return &echoOut{Reply: "echo:" + input.Message}, nil
		},
	}

	if spec.Spec() == nil {
		t.Errorf("expected non-nil Spec")
	}

	ctx := context.Background()

	res, err := spec.ExecuteAgentJSON(ctx, `{"message":"agent"}`)
	if err != nil || res.(*echoOut).Reply != "echo:agent" {
		t.Fatalf("ExecuteAgentJSON failed: %v, res=%v", err, res)
	}

	resEmpty, errEmpty := spec.ExecuteAgentJSON(ctx, "")
	if errEmpty != nil || resEmpty.(*echoOut).Reply != "echo:" {
		t.Fatalf("ExecuteAgentJSON empty failed: %v, res=%v", errEmpty, resEmpty)
	}
	resNull, errNull := spec.ExecuteAgentJSON(ctx, "null")
	if errNull != nil || resNull.(*echoOut).Reply != "echo:" {
		t.Fatalf("ExecuteAgentJSON null failed: %v, res=%v", errNull, resNull)
	}

	_, errBadJSON := spec.ExecuteAgentJSON(ctx, "{invalid-json")
	if errBadJSON == nil {
		t.Fatalf("expected error on invalid JSON")
	}
	if ae, ok := plugin.AsAgentError(errBadJSON); !ok || ae.Code != "INVALID_TOOL_ARGS" {
		t.Errorf("expected INVALID_TOOL_ARGS AgentError, got %v", errBadJSON)
	}

	nilHandlerSpec := plugin.EndpointSpec[echoIn, echoOut]{Name: "nil_handler"}
	if _, err := nilHandlerSpec.ExecuteAgentJSON(ctx, `{}`); err == nil {
		t.Errorf("expected error on nil handler in ExecuteAgentJSON")
	}
	if _, err := nilHandlerSpec.Execute(ctx, nil); err == nil {
		t.Errorf("expected error on nil handler in Execute")
	}

	resNilInput, errNilInput := spec.Execute(ctx, nil)
	if errNilInput != nil || resNilInput.(*echoOut).Reply != "echo:" {
		t.Errorf("Execute with nil input failed: %v", errNilInput)
	}
}

func TestRegisterTenantView(t *testing.T) {
	plugin.RegisterTenantView(nil, plugin.TenantView{Name: "tenant_links"})

	ctx := &plugin.Context{}
	plugin.RegisterTenantView(ctx, plugin.TenantView{Name: "tenant_links"})

	var registered plugin.TenantView
	ctx.RegisterTenantView = func(v plugin.TenantView) {
		registered = v
	}
	plugin.RegisterTenantView(ctx, plugin.TenantView{Name: "tenant_links"})
	if registered.Name != "tenant_links" {
		t.Errorf("expected tenant_links, got %s", registered.Name)
	}
}

func TestPlugin_StartSpan(t *testing.T) {
	ctx, span := plugin.StartSpan(context.Background(), "test-plugin", "test-op")
	if span == nil || ctx == nil {
		t.Errorf("expected valid ctx and span from StartSpan")
	}
	span.End()
}
