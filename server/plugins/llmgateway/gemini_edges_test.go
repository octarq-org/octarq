package llmgateway

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const geminiGeneratePath = "/v1beta/models/gemini-2.5-pro:generateContent"

func TestGeminiRefusals(t *testing.T) {
	cases := []struct {
		name, method, path, body string
		want                     int
		noCall                   bool
	}{
		{"TestGeminiRefusesARoleItCannotTranslate", http.MethodPost, geminiGeneratePath,
			`{"contents":[{"role":"tool","parts":[{"text":"hi"}]}]}`, http.StatusBadRequest, true},
		{"TestGeminiRefusesAFilePart", http.MethodPost, geminiGeneratePath,
			`{"contents":[{"role":"user","parts":[{"fileData":{"fileUri":"gs://bucket/a.pdf"}}]}]}`, http.StatusBadRequest, false},
		{"TestGeminiRefusesAToolWithoutAName", http.MethodPost, geminiGeneratePath,
			`{"contents":[{"role":"user","parts":[{"text":"hi"}]}],"tools":[{"functionDeclarations":[{"description":"no name"}]}]}`, http.StatusBadRequest, false},
		{"TestGeminiRefusesAPathWithoutAModel", http.MethodPost, "/v1beta/models/:generateContent", `{}`, http.StatusNotFound, false},
		{"TestGeminiModelLookupRefuses", http.MethodGet, "/v1beta/models/m-one:generateContent", "", http.StatusNotFound, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"ok"}}]}`,
				listBody: `{"data":[{"id":"m-one"}]}`}
			f := memberFixture(t, u, "stub-model")
			status, body := f.do(t, c.method, c.path, c.body)
			if status != c.want {
				t.Fatalf("status = %d %v, want %d", status, body, c.want)
			}
			if c.noCall && len(u.requests) != 0 {
				t.Fatal("the provider was called for a request that cannot be translated")
			}
			if c.name == "TestGeminiRefusesAFilePart" {
				errBody, _ := body["error"].(map[string]any)
				if !strings.Contains(errBody["message"].(string), "inlineData") {
					t.Fatalf("message = %v", errBody["message"])
				}
			}
		})
	}
}

func TestGeminiUpstreamFailures(t *testing.T) {
	const contents = `{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`
	cases := []struct {
		name, chatBody, listBody, method, path, body, msg string
		chatCode, listCode                                int
	}{
		{"TestGeminiReportsAProviderRefusal", `{"error":"slow down"}`, "", http.MethodPost, geminiGeneratePath, contents, "slow down", http.StatusTooManyRequests, 0},
		{"TestGeminiRefusesAnAnswerThatIsNotACompletion", `not json`, "", http.MethodPost, geminiGeneratePath, contents, "", 0, 0},
		{"TestGeminiRefusesToolArgumentsThatAreNotJSON", `{"id":"c1","model":"m","choices":[{"message":{"content":"",
			"tool_calls":[{"id":"call_0","type":"function","function":{"name":"read","arguments":"{"}}]},
			"finish_reason":"tool_calls"}]}`, "", http.MethodPost, geminiGeneratePath, contents, "", 0, 0},
		{"TestGeminiModelLookupReportsAProviderRefusal", "", `{"error":"nope"}`, http.MethodGet, "/v1beta/models/m-one", "", "", 0, http.StatusInternalServerError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			u := &upstream{chatBody: c.chatBody, listBody: c.listBody, chatCode: c.chatCode, listCode: c.listCode}
			f := memberFixture(t, u, "stub-model")
			status, body := f.do(t, c.method, c.path, c.body)
			if status != http.StatusBadGateway {
				t.Fatalf("status = %d %v", status, body)
			}
			if c.msg != "" {
				errBody, _ := body["error"].(map[string]any)
				if !strings.Contains(errBody["message"].(string), c.msg) {
					t.Fatalf("message = %v", errBody["message"])
				}
			}
		})
	}
}

func TestGeminiSendsImagesAndDropsThoughts(t *testing.T) {
	u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"ok"}}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"user","parts":[{"text":"look"},{"thought":true,"text":"thinking"},
			{"inlineData":{"mimeType":"image/png","data":"AAAA"}}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	msgs, _ := sentBody(t, u)["messages"].([]any)
	msg, _ := msgs[0].(map[string]any)
	parts, _ := msg["content"].([]any)
	if len(parts) != 2 {
		t.Fatalf("parts = %v, want text and image", parts)
	}
	image, _ := parts[1].(map[string]any)
	url, _ := image["image_url"].(map[string]any)
	if url["url"] != "data:image/png;base64,AAAA" {
		t.Fatalf("image url = %v", url["url"])
	}
	for _, p := range parts {
		part, _ := p.(map[string]any)
		if text, _ := part["text"].(string); strings.Contains(text, "thinking") {
			t.Fatal("a thought reached the provider")
		}
	}
}

func TestGeminiToolChoiceModes(t *testing.T) {
	cases := []struct {
		name string
		cfg  *gemToolConfig
		want any
	}{
		{"no config", nil, "auto"},
		{"empty config", &gemToolConfig{}, "auto"},
		{"auto", &gemToolConfig{FunctionCallingConfig: &gemCallingConfig{Mode: "AUTO"}}, "auto"},
		{"none", &gemToolConfig{FunctionCallingConfig: &gemCallingConfig{Mode: "NONE"}}, "none"},
		{"any", &gemToolConfig{FunctionCallingConfig: &gemCallingConfig{Mode: "ANY"}}, "required"},
		{"any with one name", &gemToolConfig{FunctionCallingConfig: &gemCallingConfig{
			Mode: "ANY", AllowedFunctionNames: []string{"read"}}},
			map[string]any{"type": "function", "function": map[string]string{"name": "read"}}},
	}
	for _, c := range cases {
		got := geminiToolChoice(c.cfg)
		if !sameJSON(t, got, c.want) {
			t.Fatalf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func sameJSON(t *testing.T, a, b any) bool {
	t.Helper()
	ea, _ := json.Marshal(a)
	eb, _ := json.Marshal(b)
	return string(ea) == string(eb)
}

func TestGeminiResponseFormatModes(t *testing.T) {
	schema := geminiResponseFormat(&gemGeneration{
		ResponseJSONSchema: json.RawMessage(`{"type":"object"}`),
	})
	if !strings.Contains(mustJSON(t, schema), `"json_schema"`) {
		t.Fatalf("schema format = %s", mustJSON(t, schema))
	}
	object := geminiResponseFormat(&gemGeneration{ResponseMimeType: "application/json"})
	if !strings.Contains(mustJSON(t, object), `"json_object"`) {
		t.Fatalf("object format = %s", mustJSON(t, object))
	}
	if naked := geminiResponseFormat(&gemGeneration{ResponseMimeType: "text/plain"}); naked != nil {
		t.Fatalf("plain text set a format: %v", naked)
	}
	if null := geminiResponseFormat(&gemGeneration{ResponseJSONSchema: json.RawMessage(`null`)}); null != nil {
		t.Fatalf("a null schema set a format: %v", null)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(raw)
}

func TestGeminiAnswersAModelLookup(t *testing.T) {
	u := &upstream{listBody: `{"data":[{"id":"m-one"}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodGet, "/v1beta/models/m-one", "")
	if status != http.StatusOK {
		t.Fatalf("lookup = %d %v", status, body)
	}
	if body["name"] != "models/m-one" {
		t.Fatalf("name = %v", body["name"])
	}
	status, body = f.do(t, http.MethodGet, "/v1beta/models/nope", "")
	if status != http.StatusNotFound {
		t.Fatalf("unknown model = %d %v", status, body)
	}
}

func TestGeminiListFailsClosed(t *testing.T) {
	f := newHTTPFixture(t, 1, 1, "member")
	if status, body := f.do(t, http.MethodGet, "/v1beta/models", ""); status != http.StatusServiceUnavailable {
		t.Fatalf("no provider = %d %v", status, body)
	}

	u := &upstream{listBody: `{"error":"nope"}`, listCode: http.StatusInternalServerError}
	g := memberFixture(t, u, "stub-model")
	if status, body := g.do(t, http.MethodGet, "/v1beta/models", ""); status != http.StatusBadGateway {
		t.Fatalf("refusing provider = %d %v", status, body)
	}
}

func TestGeminiStreamsTheToolArgumentFailure(t *testing.T) {
	u := &upstream{chatBody: strings.Join([]string{
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_0","type":"function","function":{"name":"read","arguments":"{"}}]}}]}`,
		`data: [DONE]`,
		``,
	}, "\n\n")}
	f := memberFixture(t, u, "stub-model")

	status, body := doRaw(t, f, "/v1beta/models/gemini-2.5-pro:streamGenerateContent?alt=sse")
	if status != http.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if !strings.Contains(body, `"status":"UNAVAILABLE"`) {
		t.Fatalf("no error frame in:\n%s", body)
	}
}

func doRaw(t *testing.T, f *httpFixture, path string) (int, string) {
	t.Helper()
	status, _, body := postStream(t, f, path, `{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)
	return status, body
}

func TestGeminiStreamReportsAProviderRefusal(t *testing.T) {
	u := &upstream{chatBody: `{"error":"down"}`, chatCode: http.StatusServiceUnavailable}
	f := memberFixture(t, u, "stub-model")

	status, body := doRaw(t, f, "/v1beta/models/gemini-2.5-pro:streamGenerateContent?alt=sse")
	if status != http.StatusBadGateway {
		t.Fatalf("status = %d body %s", status, body)
	}
	if !strings.Contains(body, `"status":"UNAVAILABLE"`) {
		t.Fatalf("body = %s", body)
	}
}

func TestGeminiStreamWithoutSSEAnswersAnArray(t *testing.T) {
	u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"hi"},"finish_reason":"length"}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:streamGenerateContent",
		`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	if _, ok := body["candidates"]; ok {
		t.Fatalf("a single object came back, want an array: %v", body)
	}
}

func TestGeminiMapsEmptyAndFilteredAnswers(t *testing.T) {
	u := &upstream{chatBody: `{"choices":[]}`}
	f := memberFixture(t, u, "stub-model")
	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	candidates, _ := body["candidates"].([]any)
	if len(candidates) != 1 {
		t.Fatalf("candidates = %v", candidates)
	}

	u.chatBody = `{"choices":[{"message":{"content":""},"finish_reason":"content_filter"}]}`
	status, body = f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	candidate, _ := body["candidates"].([]any)[0].(map[string]any)
	if candidate["finishReason"] != "SAFETY" {
		t.Fatalf("finishReason = %v, want SAFETY", candidate["finishReason"])
	}
}

func TestGeminiAnswersAnOrphanFunctionResponse(t *testing.T) {
	u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"ok"}}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"user","parts":[{"functionResponse":{"name":"read","response":{}}}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	msgs, _ := sentBody(t, u)["messages"].([]any)
	msg, _ := msgs[0].(map[string]any)
	if msg["tool_call_id"] != "call_read" || msg["content"] != "{}" {
		t.Fatalf("tool message = %v", msg)
	}
}

func TestGeminiCountsAWholeTurn(t *testing.T) {
	f := memberFixture(t, &upstream{}, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:countTokens", `{
		"systemInstruction":{"parts":[{"text":"Be brief."}]},
		"contents":[
			{"role":"user","parts":[{"text":"read a.go"},{"inlineData":{"mimeType":"image/png","data":"AAAA"}}]},
			{"role":"model","parts":[{"functionCall":{"name":"read","args":{"path":"a.go"}}}]},
			{"role":"user","parts":[{"functionResponse":{"name":"read","response":{"output":"package a"}}}]}
		],
		"tools":[{"functionDeclarations":[{"name":"read","description":"Read a file",
			"parameters":{"type":"object"}}]}]
	}`)
	if status != http.StatusOK {
		t.Fatalf("countTokens = %d %v", status, body)
	}
	total, _ := body["totalTokens"].(float64)
	if total < 1600 {
		t.Fatalf("totalTokens = %v, want the image charged as a block", total)
	}
}

func TestGeminiRefusesAnUnattributedRequest(t *testing.T) {
	f := memberFixture(t, &upstream{}, "stub-model")
	f.plugin.pctx = nil

	if status, _ := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:countTokens", `{}`); status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", status)
	}
}

func TestGeminiRefusesAnInvalidProviderSelector(t *testing.T) {
	f := memberFixture(t, &upstream{}, "stub-model")

	if status, body := f.do(t, http.MethodGet, "/v1beta/models?provider=12abc", ""); status != http.StatusBadRequest {
		t.Fatalf("list = %d %v", status, body)
	}
	if status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:countTokens?provider=0", `{}`); status != http.StatusBadRequest {
		t.Fatalf("action = %d %v", status, body)
	}
}

func TestGeminiActionRefusesWithoutAProvider(t *testing.T) {
	f := newHTTPFixture(t, 1, 1, "member")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:countTokens", `{}`)
	if status != http.StatusServiceUnavailable {
		t.Fatalf("status = %d %v", status, body)
	}
	errBody, _ := body["error"].(map[string]any)
	if errBody["status"] != "FAILED_PRECONDITION" {
		t.Fatalf("error = %v", body)
	}
}

func TestGeminiAnswersAFunctionResponseWithoutAnObject(t *testing.T) {
	u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"ok"}}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"model","parts":[{"functionCall":{"name":"read"}}]},
			{"role":"user","parts":[{"functionResponse":{"name":"read","response":null}}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	msgs, _ := sentBody(t, u)["messages"].([]any)
	msg, _ := msgs[1].(map[string]any)
	if msg["content"] != "{}" {
		t.Fatalf("tool content = %v, want an empty object", msg["content"])
	}
}

func TestGeminiDefaultsAnEmptySchemaAndEmptyArguments(t *testing.T) {
	u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"ok"}}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"user","parts":[{"text":"hi"}]},
			{"role":"model","parts":[{"functionCall":{"name":"ping","args":null}}]}],
		  "tools":[{"functionDeclarations":[{"name":"ping"}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	sent := sentBody(t, u)
	tools, _ := sent["tools"].([]any)
	tool, _ := tools[0].(map[string]any)
	fn, _ := tool["function"].(map[string]any)
	if params, _ := fn["parameters"].(map[string]any); params["type"] != "object" {
		t.Fatalf("parameters = %v, want an object schema", fn["parameters"])
	}
	msgs, _ := sent["messages"].([]any)
	assistant, _ := msgs[1].(map[string]any)
	calls, _ := assistant["tool_calls"].([]any)
	call, _ := calls[0].(map[string]any)
	args, _ := call["function"].(map[string]any)
	if args["arguments"] != "{}" {
		t.Fatalf("arguments = %v, want {}", args["arguments"])
	}
}

func TestGeminiSendNoTextFromAThoughtOnlyTurn(t *testing.T) {
	u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"ok"}}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"systemInstruction":{"parts":[{"thought":true,"text":"plan"}]},
		  "contents":[{"role":"user","parts":[{"thought":true,"text":"plan"}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	msgs, _ := sentBody(t, u)["messages"].([]any)
	if len(msgs) != 1 {
		t.Fatalf("messages = %v, want one user turn and no system prompt", msgs)
	}
	msg, _ := msgs[0].(map[string]any)
	if msg["role"] != "user" {
		t.Fatalf("message = %v", msg)
	}
}

func TestGeminiReportsAnUnreachableProvider(t *testing.T) {
	f := newHTTPFixture(t, 1, 1, "member")
	createProvider(t, f, ProviderInput{Name: "stub", Backend: "openai", APIKey: "k-test",
		BaseURL: "http://127.0.0.1:1", Model: "stub-model"})

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)
	if status != http.StatusBadGateway {
		t.Fatalf("status = %d %v", status, body)
	}
}

func TestGeminiModelLookupNeedsAProvider(t *testing.T) {
	f := newHTTPFixture(t, 1, 1, "member")
	if status, body := f.do(t, http.MethodGet, "/v1beta/models/m-one", ""); status != http.StatusServiceUnavailable {
		t.Fatalf("no provider = %d %v", status, body)
	}
}

func TestGeminiStreamsACallWithoutArguments(t *testing.T) {
	u := &upstream{chatBody: strings.Join([]string{
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"call_0","type":"function","function":{"name":"ping"}}]}}]}`,
		`data: {"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		`data: [DONE]`,
		``,
	}, "\n\n")}
	f := memberFixture(t, u, "stub-model")

	status, body := doRaw(t, f, "/v1beta/models/gemini-2.5-pro:streamGenerateContent?alt=sse")
	if status != http.StatusOK {
		t.Fatalf("status = %d body %s", status, body)
	}
	if !strings.Contains(body, `"functionCall":{"name":"ping","args":{}}`) {
		t.Fatalf("no call frame in:\n%s", body)
	}
}

func TestGeminiAnswersACallWithoutArguments(t *testing.T) {
	u := &upstream{chatBody: `{"id":"c1","model":"m","choices":[{"message":{"content":"",
		"tool_calls":[{"id":"call_0","type":"function","function":{"name":"ping","arguments":""}}]},
		"finish_reason":"tool_calls"}]}`}
	f := memberFixture(t, u, "stub-model")

	status, body := f.do(t, http.MethodPost, "/v1beta/models/gemini-2.5-pro:generateContent",
		`{"contents":[{"role":"user","parts":[{"text":"hi"}]}]}`)
	if status != http.StatusOK {
		t.Fatalf("status = %d %v", status, body)
	}
	candidate, _ := body["candidates"].([]any)[0].(map[string]any)
	content, _ := candidate["content"].(map[string]any)
	parts, _ := content["parts"].([]any)
	part, _ := parts[0].(map[string]any)
	call, _ := part["functionCall"].(map[string]any)
	if len(call["args"].(map[string]any)) != 0 {
		t.Fatalf("args = %v, want {}", call["args"])
	}
}
