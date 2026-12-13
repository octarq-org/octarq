package llmgateway

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type sseSink struct {
	w       http.ResponseWriter
	flusher http.Flusher
	named   bool
	crlf    bool
}

func newSSESink(w http.ResponseWriter, named, crlf bool) *sseSink {
	flusher, _ := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.WriteHeader(http.StatusOK)
	return &sseSink{w: w, flusher: flusher, named: named, crlf: crlf}
}

func (s *sseSink) frame(name string, raw []byte) {
	switch {
	case s.named && s.crlf:
		fmt.Fprintf(s.w, "event: %s\r\ndata: %s\r\n\r\n", name, raw)
	case s.named:
		fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", name, raw)
	case s.crlf:
		fmt.Fprintf(s.w, "data: %s\r\n\r\n", raw)
	default:
		fmt.Fprintf(s.w, "data: %s\n\n", raw)
	}
	if s.flusher != nil {
		s.flusher.Flush()
	}
}

func (s *sseSink) send(name string, payload any) bool {
	raw, err := json.Marshal(payload)
	if err != nil {
		return false
	}
	s.frame(name, raw)
	return true
}

func seenTool[V any](tools map[int]V, index int) bool {
	_, ok := tools[index]
	return ok
}
