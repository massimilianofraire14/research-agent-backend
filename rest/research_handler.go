package rest

import (
	"encoding/json"
	"net/http"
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

	response := researchResponse{
		Message: "Research endpoint is working.",
	}

	writeJSON(w, http.StatusOK, response)

}
