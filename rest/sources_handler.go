package rest

import (
	"mime/multipart"
	"net/http"
	"strings"
)

type uploadedFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Type string `json:"type"`
}

type uploadResponse struct {
	Uploaded []uploadedFile `json:"uploaded"`
}

const maxUploadMemory = 10 << 20 // 10 MB

func isTextFile(fileHeader *multipart.FileHeader) bool {
	contentType := fileHeader.Header.Get("Content-Type")
	return contentType == "" || strings.HasPrefix(contentType, "text/")
}

func sourceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
		writeJSONError(w, http.StatusBadRequest, "failed to parse multipart form")
		return
	}

	fileHeaders := r.MultipartForm.File["files"]

	if len(fileHeaders) == 0 {
		writeJSONError(w, http.StatusBadRequest, "no files uploaded")
		return
	}

	uploaded := make([]uploadedFile, 0, len(fileHeaders))

	for _, fileHeader := range fileHeaders {
		if !isTextFile(fileHeader) {
			writeJSONError(w, http.StatusBadRequest, "only text files are allowed")
			return
		}

		uploaded = append(uploaded, uploadedFile{
			Name: fileHeader.Filename,
			Size: fileHeader.Size,
			Type: fileHeader.Header.Get("Content-Type"),
		})
	}

	response := uploadResponse{Uploaded: uploaded}
	writeJSON(w, http.StatusOK, response)

}
