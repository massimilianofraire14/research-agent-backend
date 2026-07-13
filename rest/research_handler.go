package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type researchRequest struct {
	Request string `json:"request"`
}

type researchResponse struct {
	Message string `json:"message"`
}

func researchHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var request researchRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(request.Request) == "" {
		writeJSONError(w, http.StatusBadRequest, "request field is required")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSONError(w, http.StatusInternalServerError, "streaming is not supported")
		return
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")

	chunks := []string{
		"# Research Report\n\n",
		fmt.Sprintf("Research request: **%s**\n\n", request.Request),
		"## Summary \n\n",
		"This is a temporary streamed response from the Go backend. \n\n",
		"## Next step \n\n",
		"The placeholder chunks will later be replaed by LLM-generated output. \n",
	}

	for _, chunk := range chunks {
		select {
		case <-r.Context().Done():
			return
		default:
		}

		if _, err := fmt.Fprint(w, chunk); err != nil {
			return
		}

		flusher.Flush()

		time.Sleep(500 * time.Millisecond)
	}
}
