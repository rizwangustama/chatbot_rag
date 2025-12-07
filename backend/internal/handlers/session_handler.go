package handlers

import (
	"encoding/json"
	"net/http"

	"rag_chatbot_go/auth"
	"rag_chatbot_go/internal/services"

	"github.com/rs/zerolog/log"
)

type SessionHandler struct {
	sessionService *services.SessionService
}

func NewSessionHandler(sessionService *services.SessionService) *SessionHandler {
	return &SessionHandler{sessionService: sessionService}
}

func (h *SessionHandler) GetSessions(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		auth.RespondJSON(w, false, "Method not allowed", nil, http.StatusMethodNotAllowed)
		return
	}

	email := r.Context().Value("user_email").(string)
	sessions, err := h.sessionService.GetUserSessions(email)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch sessions")
		auth.RespondJSON(w, false, "Failed to fetch sessions", nil, http.StatusInternalServerError)
		return
	}

	auth.RespondJSON(w, true, "Sessions fetched", sessions, http.StatusOK)
}

func (h *SessionHandler) CreateSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		auth.RespondJSON(w, false, "Method not allowed", nil, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.RespondJSON(w, false, "Invalid request", nil, http.StatusBadRequest)
		return
	}

	email := r.Context().Value("user_email").(string)
	session, err := h.sessionService.CreateSession(email, req.Title)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create session")
		auth.RespondJSON(w, false, err.Error(), nil, http.StatusBadRequest)
		return
	}

	auth.RespondJSON(w, true, "Session created", session, http.StatusOK)
}

func (h *SessionHandler) DeleteSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		auth.RespondJSON(w, false, "Method not allowed", nil, http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SessionID uint `json:"session_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.RespondJSON(w, false, "Invalid request", nil, http.StatusBadRequest)
		return
	}

	email := r.Context().Value("user_email").(string)
	err := h.sessionService.DeleteSession(email, req.SessionID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to delete session")
		auth.RespondJSON(w, false, "Failed to delete session", nil, http.StatusInternalServerError)
		return
	}

	auth.RespondJSON(w, true, "Session deleted", nil, http.StatusOK)
}
