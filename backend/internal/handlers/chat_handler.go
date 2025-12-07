package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"rag_chatbot_go/auth"
	"rag_chatbot_go/internal/services"
	"rag_chatbot_go/rag"

	"github.com/rs/zerolog/log"
)

type ChatHandler struct {
	chatService *services.ChatService
	ragService  *rag.RAGService
}

func NewChatHandler(chatService *services.ChatService, ragService *rag.RAGService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		ragService:  ragService,
	}
}

type ChatRequest struct {
	Query     string `json:"query"`
	SessionID uint   `json:"session_id"`
}

type ChatResponse struct {
	Answer string `json:"answer"`
}

func (h *ChatHandler) HandleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		auth.RespondJSON(w, false, "Method not allowed", nil, http.StatusMethodNotAllowed)
		return
	}

	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		auth.RespondJSON(w, false, "Invalid request", nil, http.StatusBadRequest)
		return
	}

	answer, err := h.ragService.AnswerQuery(req.SessionID, req.Query)
	if err != nil {
		log.Error().Err(err).Msg("Chat error")
		auth.RespondJSON(w, false, "Error generating answer", nil, http.StatusInternalServerError)
		return
	}

	email := r.Context().Value("user_email").(string)

	// Check if this is the first message in session
	go func() {
		count, _ := h.chatService.GetSessionMessageCount(req.SessionID)
		if count == 0 {
			h.chatService.AutoUpdateSessionTitle(email, req.SessionID, req.Query)
		}

		// Save messages
		h.chatService.SaveMessage(email, req.SessionID, "user", req.Query)
		h.chatService.SaveMessage(email, req.SessionID, "bot", answer)
	}()

	log.Info().Str("query", req.Query).Msg("Answer generated")
	auth.RespondJSON(w, true, "Answer generated", ChatResponse{Answer: answer}, http.StatusOK)
}

func (h *ChatHandler) GetSessionMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		auth.RespondJSON(w, false, "Method not allowed", nil, http.StatusMethodNotAllowed)
		return
	}

	sessionIDStr := r.URL.Query().Get("session_id")
	if sessionIDStr == "" {
		auth.RespondJSON(w, false, "session_id required", nil, http.StatusBadRequest)
		return
	}

	var sessionID uint
	if _, err := fmt.Sscanf(sessionIDStr, "%d", &sessionID); err != nil {
		auth.RespondJSON(w, false, "Invalid session_id", nil, http.StatusBadRequest)
		return
	}

	email := r.Context().Value("user_email").(string)
	messages, err := h.chatService.GetSessionMessages(email, sessionID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to fetch messages")
		auth.RespondJSON(w, false, "Failed to fetch messages", nil, http.StatusInternalServerError)
		return
	}

	auth.RespondJSON(w, true, "Messages fetched", messages, http.StatusOK)
}
