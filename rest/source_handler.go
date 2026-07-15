package rest

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"research-agent-backend/embeddings"
	"research-agent-backend/sources"
)

const maxUploadMemory = 10 << 20 // 10 MiB
const maxUploadSize = 20 << 20   // 20 MiB

const defaultChunkSize = 200
const defaultChunkOverlap = 40

type uploadedFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Type string `json:"type"`
}

type uploadResponse struct {
	Uploaded []uploadedFile `json:"uploaded"`
}

func isTextFile(fileHeader *multipart.FileHeader) bool {
	contentType := fileHeader.Header.Get("Content-Type")
	return contentType == "" || strings.HasPrefix(contentType, "text/")
}

func sourceHandler(store *sources.Store, embedder embeddings.Embedder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

		if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
			var maxBytesError *http.MaxBytesError

			if errors.As(err, &maxBytesError) {
				writeJSONError(
					w,
					http.StatusRequestEntityTooLarge,
					"upload exceeds maximum allowed size",
				)
				return
			}

			writeJSONError(
				w,
				http.StatusBadRequest,
				"failed to parse multipart form",
			)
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

			file, err := fileHeader.Open()
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "failed to open uploaded file")
				return
			}

			content, err := io.ReadAll(file)
			closeErr := file.Close()

			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "failed to read uploaded file")
				return
			}

			if closeErr != nil {
				writeJSONError(w, http.StatusInternalServerError, "failed to close uploaded file")
				return
			}

			contentType := fileHeader.Header.Get("Content-Type")

			documentContent := string(content)

			if strings.TrimSpace(documentContent) == "" {
				writeJSONError(w, http.StatusBadRequest, "uploaded file is empty")
				return
			}

			chunks := sources.ChunkText(
				documentContent,
				defaultChunkSize,
				defaultChunkOverlap,
			)

			chunkEmbeddings, err := embedder.Embed(r.Context(), chunks)

			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "failed to generate embeddings for chunks")
				return
			}

			document := store.Create(
				fileHeader.Filename,
				contentType,
				documentContent,
			)

			store.CreateChunks(document.ID, document.Name, chunks, chunkEmbeddings)

			uploaded = append(uploaded, uploadedFile{
				Name: fileHeader.Filename,
				Size: fileHeader.Size,
				Type: contentType,
			})
		}

		response := uploadResponse{Uploaded: uploaded}
		writeJSON(w, http.StatusOK, response)

	}
}
