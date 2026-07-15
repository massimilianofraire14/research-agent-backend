package rest

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"research-agent-backend/agent"
)

const defaultTopK = 5

type researchRequest struct {
	Request string `json:"request"`
}

func researchHandler(researchAgent *agent.Agent) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {

			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var request researchRequest

		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		if strings.TrimSpace(request.Request) == "" {
			writeJSONError(w, http.StatusBadRequest, "request is required")
			return
		}

		flusher, ok := w.(http.Flusher)
		if !ok {
			writeJSONError(w, http.StatusInternalServerError, "streaming is not supported by this server")
			return
		}

		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")

		w.Header().Set("Cache-Control", "no-cache")

		streamStarted := false

		err := researchAgent.Research(r.Context(), request.Request, func(chunk string) error {
			if _, err := fmt.Fprint(w, chunk); err != nil {
				return err
			}

			streamStarted = true
			flusher.Flush()
			return nil
		},
		)

		if err != nil {
			log.Printf("research request failed: %v", err)

			if !streamStarted {
				writeJSONError(w, http.StatusBadGateway, "failed to generate research report")
			}
			return
		}
	}
}
