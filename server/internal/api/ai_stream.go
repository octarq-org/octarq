package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	aguievents "github.com/ag-ui-protocol/ag-ui/sdks/community/go/pkg/core/events"
	ssewriter "github.com/ag-ui-protocol/ag-ui/sdks/community/go/pkg/encoding/sse"
	"github.com/octarq-org/octarq-plugins/contracts"
	"github.com/octarq-org/octarq/server/agent/agui"
	"github.com/octarq-org/octarq/server/agent/harness"
	"github.com/octarq-org/octarq/server/internal/apierror"
	"github.com/octarq-org/octarq/server/internal/auth"
	"github.com/octarq-org/octarq/server/plugin"
)

const spendWriteTimeout = 10 * time.Second

const spendSourceChat = "chat"

type AIChatStreamMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

type AIChatStreamRequest struct {
	ThreadID string                `json:"threadId"`
	RunID    string                `json:"runId"`
	Messages []AIChatStreamMessage `json:"messages"`

	Model     string `json:"model,omitempty"`
	Thinking  *bool  `json:"thinking,omitempty"`
	AccountID string `json:"accountId,omitempty"`

	Tools          json.RawMessage `json:"tools,omitempty"`
	State          json.RawMessage `json:"state,omitempty"`
	Context        json.RawMessage `json:"context,omitempty"`
	ForwardedProps json.RawMessage `json:"forwardedProps,omitempty"`
	Resume         json.RawMessage `json:"resume,omitempty"`
}

const (
	maxPageContextEntries  = 8
	maxPageContextDescLen  = 128
	maxPageContextValueLen = 512
)

type pageContextEntry struct {
	Description string `json:"description"`
	Value       string `json:"value"`
}

func parsePageContext(raw json.RawMessage) ([]pageContextEntry, string) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, ""
	}
	var entries []pageContextEntry
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&entries); err != nil {
		return nil, "Invalid context payload; expected an array of description/value objects."
	}
	if dec.More() {
		return nil, "Invalid context payload; expected an array of description/value objects."
	}
	if len(entries) > maxPageContextEntries {
		return nil, "Context may contain at most 8 entries."
	}
	for _, e := range entries {
		if utf8.RuneCountInString(e.Description) > maxPageContextDescLen {
			return nil, "Context description must be at most 128 characters."
		}
		if utf8.RuneCountInString(e.Value) > maxPageContextValueLen {
			return nil, "Context value must be at most 512 characters."
		}
	}
	return entries, ""
}

func formatPageContext(entries []pageContextEntry) string {
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	for _, e := range entries {
		desc := strings.TrimSpace(e.Description)
		val := strings.TrimSpace(e.Value)
		if desc == "" && val == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		if desc != "" && val != "" {
			b.WriteString(desc)
			b.WriteString(": ")
			b.WriteString(val)
		} else if desc != "" {
			b.WriteString(desc)
		} else {
			b.WriteString(val)
		}
	}
	if b.Len() == 0 {
		return ""
	}
	return harness.FenceUntrustedEvent("page_context", b.String())
}

func findPendingApprovalStep(turn *harness.Turn) (string, string, bool) {
	if turn == nil {
		return "", "", false
	}
	for i := len(turn.Steps) - 1; i >= 0; i-- {
		if errors.Is(turn.Steps[i].Err, harness.ErrApprovalRequired) {
			return turn.Steps[i].ToolName, turn.Steps[i].ArgsJSON, true
		}
	}
	return "", "", false
}

func emptyJSON(raw json.RawMessage) bool {
	switch strings.TrimSpace(string(raw)) {
	case "", "null", "[]", "{}":
		return true
	}
	return false
}

func parseRunInput(msgs []AIChatStreamMessage) ([]harness.Message, string, string) {
	if len(msgs) == 0 {
		return nil, "", "Messages list cannot be empty; provide at least one message."
	}
	parsed := make([]harness.Message, 0, len(msgs))
	for _, m := range msgs {
		role := strings.ToLower(strings.TrimSpace(m.Role))
		if role != "user" && role != "assistant" {
			return nil, "", "Only user and assistant messages are accepted."
		}
		var content string
		if err := json.Unmarshal(m.Content, &content); err != nil {
			return nil, "", "Message content must be text."
		}
		parsed = append(parsed, harness.Message{Role: role, Content: content})
	}
	last := parsed[len(parsed)-1]
	if last.Role != "user" {
		return nil, "", "The last message must come from the user."
	}
	if strings.TrimSpace(last.Content) == "" {
		return nil, "", "The last message must have text."
	}
	return parsed[:len(parsed)-1], last.Content, ""
}

func (h *Handler) SetEndpointSource(src harness.EndpointSource) {
	h.endpointSource = src
}

func (h *Handler) aiChatStream(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, r, http.StatusMethodNotAllowed, "", "Method not allowed; use POST for streaming chat")
		return
	}

	r2, ok := h.auth.AuthenticateRequest(r)
	if !ok {
		writeErr(w, r, http.StatusUnauthorized, "", "Authentication required; sign in to continue")
		return
	}
	r = r2

	orgID, err := h.requireOrg(r)
	if err != nil {
		writeErr(w, r, http.StatusBadRequest, "", err.Error())
		return
	}

	var req AIChatStreamRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		writeErr(w, r, http.StatusBadRequest, "", "Malformed JSON body: "+err.Error()+"; check request payload")
		return
	}
	if dec.More() {
		writeErr(w, r, http.StatusBadRequest, "", "Malformed JSON body; send one object.")
		return
	}

	history, input, msg := parseRunInput(req.Messages)
	if msg != "" {
		writeErr(w, r, http.StatusBadRequest, "", msg)
		return
	}

	if !emptyJSON(req.Tools) {
		writeErr(w, r, http.StatusBadRequest, "", "Client tools are not supported; the server compiles its own tool list.")
		return
	}
	if !emptyJSON(req.State) {
		writeErr(w, r, http.StatusBadRequest, "", "Run state is not supported.")
		return
	}
	pageContext, ctxErrMsg := parsePageContext(req.Context)
	if ctxErrMsg != "" {
		writeErr(w, r, http.StatusBadRequest, "", ctxErrMsg)
		return
	}
	if !emptyJSON(req.ForwardedProps) {
		writeErr(w, r, http.StatusBadRequest, "", "Forwarded properties are not supported.")
		return
	}
	if !emptyJSON(req.Resume) {
		writeErr(w, r, http.StatusBadRequest, "", "Run resume is not supported.")
		return
	}

	threadID := strings.TrimSpace(req.ThreadID)
	if len(threadID) > 128 {
		writeErr(w, r, http.StatusBadRequest, "", "The thread ID must have 1 to 128 characters.")
		return
	}
	runID := strings.TrimSpace(req.RunID)
	if len(runID) > 64 {
		writeErr(w, r, http.StatusBadRequest, "", "The run ID must have 1 to 64 characters.")
		return
	}
	if threadID == "" {
		threadID = newStreamID("thread")
	}
	if runID == "" {
		runID = newStreamID("run")
	}

	p, err := h.llmFor(orgID)
	if err != nil {
		writeErr(w, r, http.StatusBadRequest, "", err.Error())
		return
	}

	spec, err := h.harnessSpec(r.Context(), orgID)
	if err != nil {
		writeErr(w, r, http.StatusInternalServerError, "", "The workspace's agent harness spec is invalid. Ask an administrator to republish it.")
		return
	}

	model := p.DefaultModel()
	if req.Model != "" {
		model = req.Model
	}

	ledger := h.spend()
	billingAccount := strings.TrimSpace(req.AccountID)
	if billingAccount != "" {
		if !h.callerHoldsRole(r, auth.RoleAdmin) {
			writeErr(w, r, http.StatusForbidden, "", "Workspace permission denied; higher workspace role required")
			return
		}
	} else {
		defaultID, err := ledger.DefaultAccount(r.Context(), orgID)
		if err != nil {
			if !errors.Is(err, contracts.ErrSpendUnavailable) {
				writeBillingRefusal(w, r, err)
				return
			}
		} else {
			billingAccount = strings.TrimSpace(defaultID)
		}
	}
	if billingAccount != "" {
		if err := ledger.AuthorizeTurn(r.Context(), orgID, billingAccount, model); err != nil {
			writeBillingRefusal(w, r, err)
			return
		}
	}

	var cost func(input, output, cacheRead, cacheWrite int) float64
	if spec.MaxCostUSD > 0 {
		cost, err = ledger.TurnCost(r.Context(), orgID, model)
		if err != nil {
			writeBillingRefusal(w, r, err)
			return
		}
	}
	budget := harness.BudgetFromSpec(spec, cost)

	maxSteps, err := spec.EffectiveMaxSteps(false)
	if err != nil {
		writeErr(w, r, http.StatusInternalServerError, "", "The workspace's agent harness spec is invalid. Ask an administrator to republish it.")
		return
	}
	spec = spec.WithMaxSteps(maxSteps)

	proposer, hasApproval := plugin.LookupServiceAs[plugin.ApprovalProposer](h.LookupService, plugin.ServiceApprovalProposer)
	allowApproval := hasApproval && proposer != nil && proposer.ApprovalAvailable(r.Context()) && h.endpointSource != nil
	executor := harness.NewRegistryExecutor(h.endpointSource)
	guard, catalog := buildStreamGuardAndCatalog(h.endpointSource, spec, allowApproval)
	systemPrompt := catalog.SystemPrompt(spec)
	if fenced := formatPageContext(pageContext); fenced != "" {
		systemPrompt = systemPrompt + "\n\n" + fenced
	}

	tracer := harness.NewRecordingTracer()
	adapter := &harness.CompleterAdapter{Provider: p}
	var runnerOpts []harness.RunnerOption
	runnerOpts = append(runnerOpts,
		harness.WithGuard(guard),
		harness.WithTracer(tracer),
		harness.WithProfile(spec.Profile),
		harness.WithSystem(systemPrompt),
		harness.WithMaxSteps(maxSteps),
		harness.WithBudget(budget),
	)
	if req.Model != "" {
		runnerOpts = append(runnerOpts, harness.WithModel(req.Model))
	}

	runner, err := harness.NewRunner(adapter, executor, runnerOpts...)
	if err != nil {
		writeErr(w, r, http.StatusInternalServerError, "", "The workspace's agent harness spec is invalid. Ask an administrator to republish it.")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	flusher, _ := w.(http.Flusher)
	out := newChatStream(r.Context(), w, flusher)
	defer out.stop()

	stream := agui.New(out.emit, threadID, runID)
	out.emit(aguievents.NewRunStartedEvent(threadID, runID))

	session := &harness.Session{
		ID:      threadID,
		OrgID:   orgID,
		Channel: "web",
		History: history,
	}

	thinking := true
	if req.Thinking != nil {
		thinking = *req.Thinking
	}

	turn := &harness.Turn{
		Input:    input,
		Thinking: thinking,
	}

	var runErr error
	if sr, ok := runner.(harness.StreamRunner); ok {
		runErr = sr.Stream(r.Context(), session, turn, stream)
	} else {
		runErr = runner.Run(r.Context(), session, turn)
	}

	if !stream.WroteText() && runErr == nil {
		stream.Say(lastAssistantText(session))
	}

	h.auditAgentTurn(r, orgID, session.ID, turn, tracer.Events(), catalog, spec, model)

	if stream.Err() != nil {
		return
	}

	if errors.Is(runErr, harness.ErrApprovalRequired) && allowApproval {
		pendingTool, pendingArgs, found := findPendingApprovalStep(turn)
		if !found {
			runErr = errors.New("approval required but pending tool call was not recorded")
		} else {
			ticket, proposeErr := proposer.ProposeApproval(r.Context(), plugin.ApprovalProposal{
				OrgID:    orgID,
				ThreadID: threadID,
				Tool:     pendingTool,
				ArgsJSON: pendingArgs,
				Channel:  "web",
			})
			if proposeErr != nil {
				runErr = proposeErr
			} else if ticket == nil {
				runErr = errors.New("approval proposer returned no ticket")
			} else {
				status := ticket.Status
				if status == "" {
					status = "pending"
				}
				toolName := ticket.Tool
				if toolName == "" {
					toolName = pendingTool
				}
				stream.EmitApproval(toolName, pendingArgs, ticket.ID, status)
				if !stream.WroteText() {
					stream.Say(fmt.Sprintf("Approval required to run %s.", toolName))
				}
				runErr = nil
			}
		}
		if stream.Err() != nil {
			return
		}
	}

	if billingAccount != "" {
		err := recordTurnSpend(r.Context(), ledger, orgID, contracts.TurnSpend{
			AccountID:        billingAccount,
			Model:            model,
			InputTokens:      turn.InputTokens,
			OutputTokens:     turn.OutputTokens,
			ReasoningTokens:  turn.ReasoningTokens,
			CacheReadTokens:  turn.CacheReadTokens,
			CacheWriteTokens: turn.CacheWriteTokens,
			Source:           spendSourceChat,
			SessionID:        threadID,
			TurnID:           runID,
		})
		if err != nil && !errors.Is(err, contracts.ErrSpendReplayed) {
			slog.Error("failed to record turn spend", "orgId", orgID, "accountId", billingAccount, "err", err)
			stream.Fail(apierror.CodeSpendNotRecorded,
				"The turn finished, but its spend was not recorded. Check the billing setup before the next turn.")
			return
		}
	}

	if runErr != nil {
		stream.Fail("", runErr.Error())
		return
	}

	stream.Finish(p.Name(), model, turn.InputTokens, turn.OutputTokens, turn.ReasoningTokens)
}

func lastAssistantText(s *harness.Session) string {
	for i := len(s.History) - 1; i >= 0; i-- {
		if s.History[i].Role == "assistant" {
			return s.History[i].Content
		}
	}
	return ""
}

func newStreamID(prefix string) string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return prefix + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return prefix + "-" + hex.EncodeToString(b[:])
}

type chatStream struct {
	ctx     context.Context
	mu      sync.Mutex
	w       http.ResponseWriter
	flusher http.Flusher
	enc     *ssewriter.SSEWriter
	done    chan struct{}
	once    sync.Once
}

func newChatStream(ctx context.Context, w http.ResponseWriter, flusher http.Flusher) *chatStream {
	c := &chatStream{
		ctx:     ctx,
		w:       w,
		flusher: flusher,
		enc:     ssewriter.NewSSEWriter(),
		done:    make(chan struct{}),
	}
	go c.keepAlive()
	return c
}

func (c *chatStream) emit(ev aguievents.Event) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.enc.WriteEvent(c.ctx, c.w, ev); err != nil {
		return err
	}
	if c.flusher != nil {
		c.flusher.Flush()
	}
	return nil
}

func (c *chatStream) keepAlive() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case <-c.ctx.Done():
			return
		case <-ticker.C:
			c.mu.Lock()
			if _, err := fmt.Fprint(c.w, ": ping\n\n"); err == nil && c.flusher != nil {
				c.flusher.Flush()
			}
			c.mu.Unlock()
		}
	}
}

func (c *chatStream) stop() {
	c.once.Do(func() { close(c.done) })
}
