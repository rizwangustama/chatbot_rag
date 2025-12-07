package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"rag_chatbot_go/auth"
	"rag_chatbot_go/rag"

	"github.com/rs/zerolog/log"
)

type UploadHandler struct {
	ragService *rag.RAGService
}

func NewUploadHandler(ragService *rag.RAGService) *UploadHandler {
	return &UploadHandler{ragService: ragService}
}

func (h *UploadHandler) HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		auth.RespondJSON(w, false, "Method not allowed", nil, http.StatusMethodNotAllowed)
		return
	}

	// 10MB max
	r.ParseMultipartForm(10 << 20)

	file, header, err := r.FormFile("file")
	if err != nil {
		log.Error().Err(err).Msg("Error retrieving file")
		auth.RespondJSON(w, false, "Error retrieving file", nil, http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Get session_id from form
	sessionIDStr := r.FormValue("session_id")
	var sessionID uint
	if _, err := fmt.Sscanf(sessionIDStr, "%d", &sessionID); err != nil || sessionID == 0 {
		auth.RespondJSON(w, false, "session_id required", nil, http.StatusBadRequest)
		return
	}

	// Save temp file
	tempFile := filepath.Join(os.TempDir(), header.Filename)
	out, err := os.Create(tempFile)
	if err != nil {
		log.Error().Err(err).Msg("Error saving file")
		auth.RespondJSON(w, false, "Error saving file", nil, http.StatusInternalServerError)
		return
	}
	defer out.Close()
	io.Copy(out, file)

	// Process PDF with session ID
	err = h.ragService.IngestPDF(sessionID, tempFile)
	if err != nil {
		log.Error().Err(err).Msg("Ingestion error")
		auth.RespondJSON(w, false, "Error processing PDF: "+err.Error(), nil, http.StatusInternalServerError)
		return
	}

	log.Info().Str("filename", header.Filename).Uint("session_id", sessionID).Msg("File uploaded and processed successfully")
	auth.RespondJSON(w, true, "File uploaded and processed successfully", nil, http.StatusOK)
}
