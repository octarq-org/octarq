package llmgateway

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/octarq-org/octarq/server/plugin"
)

type promptTokensDetails struct {
	CachedTokens int `json:"cached_tokens"`
}

type completionTokensDetails struct {
	ReasoningTokens int `json:"reasoning_tokens"`
}

type tokenUsage struct {
	PromptTokens             int                      `json:"prompt_tokens"`
	CompletionTokens         int                      `json:"completion_tokens"`
	InputTokens              int                      `json:"input_tokens"`
	OutputTokens             int                      `json:"output_tokens"`
	CacheReadInputTokens     int                      `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int                      `json:"cache_creation_input_tokens"`
	PromptTokensDetails      *promptTokensDetails     `json:"prompt_tokens_details"`
	CompletionTokensDetails  *completionTokensDetails `json:"completion_tokens_details"`
}

type normalizedUsage struct {
	Input      int
	Output     int
	Reasoning  int
	CacheRead  int
	CacheWrite int
}

func normalizeUsage(u *tokenUsage) (normalizedUsage, bool) {
	if u == nil {
		return normalizedUsage{}, false
	}
	var n normalizedUsage
	cached := 0
	if u.PromptTokensDetails != nil {
		cached = u.PromptTokensDetails.CachedTokens
	}
	if u.PromptTokens > 0 {
		n.Input = u.PromptTokens - cached
		if n.Input < 0 {
			n.Input = 0
		}
	} else {
		n.Input = u.InputTokens
	}
	if cached > 0 {
		n.CacheRead = cached
	} else if u.CacheReadInputTokens > 0 {
		n.CacheRead = u.CacheReadInputTokens
	}
	if u.CompletionTokens > 0 || u.OutputTokens == 0 {
		n.Output = u.CompletionTokens
	} else {
		n.Output = u.OutputTokens
	}
	if u.CompletionTokensDetails != nil {
		n.Reasoning = u.CompletionTokensDetails.ReasoningTokens
	}
	if u.CacheCreationInputTokens > 0 {
		n.CacheWrite = u.CacheCreationInputTokens
	}
	return n, true
}

func responseTokenCounts(u *tokenUsage) (int, int) {
	n, ok := normalizeUsage(u)
	if !ok {
		return 0, 0
	}
	return n.Input, n.Output
}

func wireTokenTotals(u *tokenUsage) (int, int, int) {
	if u == nil {
		return 0, 0, 0
	}
	if u.PromptTokens > 0 || u.InputTokens == 0 {
		cached := 0
		if u.PromptTokensDetails != nil {
			cached = u.PromptTokensDetails.CachedTokens
		}
		output := u.CompletionTokens
		if u.CompletionTokens == 0 && u.OutputTokens > 0 {
			output = u.OutputTokens
		}
		return u.PromptTokens, output, cached
	}
	cached := u.CacheReadInputTokens
	if u.PromptTokensDetails != nil && u.PromptTokensDetails.CachedTokens > 0 {
		cached = u.PromptTokensDetails.CachedTokens
	}
	input := u.InputTokens + u.CacheReadInputTokens + u.CacheCreationInputTokens
	output := u.OutputTokens
	if u.CompletionTokens > 0 {
		output = u.CompletionTokens
	}
	return input, output, cached
}

type chatCompletionUsageEnvelope struct {
	ID    string      `json:"id"`
	Model string      `json:"model"`
	Usage *tokenUsage `json:"usage"`
}

func parseRelayedChatUsage(raw []byte, fallbackModel string) (plugin.TurnSpend, bool) {
	turnID := ""
	model := fallbackModel
	var total normalizedUsage
	sawUsage := false

	consume := func(env chatCompletionUsageEnvelope) {
		if env.ID != "" {
			turnID = env.ID
		}
		if env.Model != "" {
			model = env.Model
		}
		if env.Usage == nil {
			return
		}
		if n, ok := normalizeUsage(env.Usage); ok {
			total = n
			sawUsage = true
		}
	}

	var single chatCompletionUsageEnvelope
	if err := json.Unmarshal(raw, &single); err == nil && single.Usage != nil {
		consume(single)
	} else {
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "data:") {
				continue
			}
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if payload == "" || payload == "[DONE]" {
				continue
			}
			var chunk chatCompletionUsageEnvelope
			if err := json.Unmarshal([]byte(payload), &chunk); err == nil {
				consume(chunk)
			}
		}
	}
	if !sawUsage {
		return plugin.TurnSpend{}, false
	}
	return plugin.TurnSpend{
		Model:            model,
		InputTokens:      total.Input,
		OutputTokens:     total.Output,
		ReasoningTokens:  total.Reasoning,
		CacheReadTokens:  total.CacheRead,
		CacheWriteTokens: total.CacheWrite,
		Source:           spendSourceProxy,
		TurnID:           gatewayTurnID(turnID),
	}, true
}

func gatewayTurnID(upstreamID string) string {
	if id := strings.TrimSpace(upstreamID); id != "" && len(id) <= maxTurnIDLength {
		return id
	}
	return fmt.Sprintf("gw-%d", time.Now().UnixNano())
}

func rawStringField(envelope map[string]json.RawMessage, key string) string {
	raw, ok := envelope[key]
	if !ok {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

func rawBoolField(envelope map[string]json.RawMessage, key string) bool {
	raw, ok := envelope[key]
	if !ok {
		return false
	}
	var value bool
	if json.Unmarshal(raw, &value) != nil {
		return false
	}
	return value
}

func withStreamUsage(rawBody []byte, envelope map[string]json.RawMessage) ([]byte, error) {
	options := map[string]json.RawMessage{}
	if existing, ok := envelope["stream_options"]; ok {
		_ = json.Unmarshal(existing, &options)
	}
	options["include_usage"] = json.RawMessage("true")
	merged, err := json.Marshal(options)
	if err != nil {
		return nil, err
	}
	envelope["stream_options"] = merged
	return json.Marshal(envelope)
}
