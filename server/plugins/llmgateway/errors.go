package llmgateway

import "net/http"

func anthErrorBody(kind, message string) map[string]any {
	return map[string]any{
		"type":  "error",
		"error": map[string]string{"type": kind, "message": message},
	}
}

func writeProtocolError(w http.ResponseWriter, status int, body any) {
	writeJSON(w, status, body)
}
