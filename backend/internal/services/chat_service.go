package services

import (
	"rag_chatbot_go/internal/models"
	"rag_chatbot_go/internal/repositories"
)

type ChatService struct {
	userRepo    repositories.UserRepository
	sessionRepo repositories.SessionRepository
	messageRepo repositories.MessageRepository
}

func NewChatService(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	messageRepo repositories.MessageRepository,
) *ChatService {
	return &ChatService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		messageRepo: messageRepo,
	}
}

func (s *ChatService) SaveMessage(email string, sessionID uint, role string, content string) error {
	// Verify session ownership
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return err
	}

	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return err
	}

	if session.UserID != user.ID {
		return err // Not authorized
	}

	return s.messageRepo.Create(sessionID, role, content)
}

func (s *ChatService) GetSessionMessages(email string, sessionID uint) ([]models.ChatMessage, error) {
	// Verify session ownership
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}

	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return nil, err
	}

	if session.UserID != user.ID {
		return nil, err // Not authorized
	}

	return s.messageRepo.GetBySession(sessionID)
}

func (s *ChatService) GetSessionMessageCount(sessionID uint) (int64, error) {
	return s.messageRepo.CountBySession(sessionID)
}

func (s *ChatService) AutoUpdateSessionTitle(email string, sessionID uint, query string) error {
	count, err := s.messageRepo.CountBySession(sessionID)
	if err != nil || count > 0 {
		return err
	}

	// Auto-set title from first query (max 50 chars)
	title := query
	if len(title) > 50 {
		title = title[:47] + "..."
	}

	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return err
	}

	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return err
	}

	if session.UserID != user.ID {
		return err
	}

	return s.sessionRepo.UpdateTitle(sessionID, title)
}
