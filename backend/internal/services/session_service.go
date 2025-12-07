package services

import (
	"rag_chatbot_go/internal/models"
	"rag_chatbot_go/internal/repositories"
)

type SessionService struct {
	userRepo    repositories.UserRepository
	sessionRepo repositories.SessionRepository
	messageRepo repositories.MessageRepository
}

func NewSessionService(
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	messageRepo repositories.MessageRepository,
) *SessionService {
	return &SessionService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		messageRepo: messageRepo,
	}
}

func (s *SessionService) CreateSession(email string, title string) (*models.ChatSession, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}

	return s.sessionRepo.Create(user.ID, title)
}

func (s *SessionService) GetUserSessions(email string) ([]models.ChatSession, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}

	return s.sessionRepo.GetByUser(user.ID)
}

func (s *SessionService) DeleteSession(email string, sessionID uint) error {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return err
	}

	// Verify ownership
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return err
	}

	if session.UserID != user.ID {
		return err // Not authorized
	}

	// Delete messages first
	s.messageRepo.DeleteBySession(sessionID)

	// Delete session
	return s.sessionRepo.Delete(sessionID)
}

func (s *SessionService) UpdateSessionTitle(email string, sessionID uint, title string) error {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return err
	}

	// Verify ownership
	session, err := s.sessionRepo.GetByID(sessionID)
	if err != nil {
		return err
	}

	if session.UserID != user.ID {
		return err // Not authorized
	}

	return s.sessionRepo.UpdateTitle(sessionID, title)
}
