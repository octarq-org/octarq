package llmgateway

import "unicode/utf8"

type tokenEstimate struct {
	total int
}

func (e *tokenEstimate) message() {
	e.total += 4
}

func (e *tokenEstimate) system(text string) {
	e.total += estimateTokens(text) + 4
}

func (e *tokenEstimate) text(text string) {
	e.total += estimateTokens(text)
}

func (e *tokenEstimate) image() {
	e.total += 1600
}

func (e *tokenEstimate) toolCall(name, arguments string) {
	e.total += estimateTokens(name) + estimateTokens(arguments) + 8
}

func (e *tokenEstimate) toolResult(text string) {
	e.total += estimateTokens(text) + 4
}

func (e *tokenEstimate) toolDecl(name, description, schema string) {
	e.total += estimateTokens(name) + estimateTokens(description) + estimateTokens(schema) + 8
}

func estimateTokens(text string) int {
	n := utf8.RuneCountInString(text)
	if n == 0 {
		return 0
	}
	return (n + 3) / 4
}

func estimateRequestTokens(in *anthRequest) int {
	e := tokenEstimate{total: 4}
	if system, err := systemText(in.System); err == nil {
		e.system(system)
	}
	for _, m := range in.Messages {
		e.message()
		blocks, err := parseBlocks(m.Content)
		if err != nil {
			continue
		}
		for _, b := range blocks {
			switch b.Type {
			case "text":
				e.text(b.Text)
			case "tool_use":
				e.toolCall(b.Name, string(b.Input))
			case "tool_result":
				text, _ := toolResultText(b.Content)
				e.toolResult(text)
			case "image":
				e.image()
			}
		}
	}
	for _, t := range in.Tools {
		e.toolDecl(t.Name, t.Description, string(t.InputSchema))
	}
	return e.total
}

func estimateResponsesTokens(body *oaiRequest) int {
	e := tokenEstimate{total: 4}
	for _, msg := range body.Messages {
		e.message()
		switch content := msg.Content.(type) {
		case string:
			e.text(content)
		case []oaiContentPart:
			for _, part := range content {
				if part.Type == "image_url" {
					e.image()
					continue
				}
				e.text(part.Text)
			}
		}
		for _, call := range msg.ToolCalls {
			e.toolCall(call.Function.Name, call.Function.Arguments)
		}
	}
	for _, tool := range body.Tools {
		e.toolDecl(tool.Function.Name, tool.Function.Description, string(tool.Function.Parameters))
	}
	return e.total
}

func estimateGeminiTokens(in *gemRequest) int {
	e := tokenEstimate{total: 4}
	if in.SystemInstruction != nil {
		e.system(gemPartsText(in.SystemInstruction.Parts))
	}
	for _, c := range in.Contents {
		e.message()
		for _, p := range c.Parts {
			switch {
			case p.FunctionCall != nil:
				e.toolCall(p.FunctionCall.Name, string(p.FunctionCall.Args))
			case p.FunctionResponse != nil:
				e.toolResult(string(p.FunctionResponse.Response))
			case p.InlineData != nil:
				e.image()
			default:
				e.text(p.Text)
			}
		}
	}
	for _, group := range in.Tools {
		for _, decl := range group.FunctionDeclarations {
			e.toolDecl(decl.Name, decl.Description, string(decl.Parameters))
		}
	}
	return e.total
}
