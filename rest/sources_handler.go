package rest

import "net/http"

type uploadResponse struct {
	Message string `json:"message"`
}

func sourceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	response := uploadResponse{
		Message: "Source endpoint is working.",
	}

	writeJSON(w, http.StatusOK, response)
}
