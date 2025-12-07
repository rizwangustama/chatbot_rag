package repositories

import (
	"rag_chatbot_go/internal/models"
)

type UserRepository interface {
	GetOrCreate(email string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
}

type SessionRepository interface {
	Create(userID uint, title string) (*models.ChatSession, error)
	GetByUser(userID uint) ([]models.ChatSession, error)
	GetByID(sessionID uint) (*models.ChatSession, error)
	UpdateTitle(sessionID uint, title string) error
	Delete(sessionID uint) error
	CountByUser(userID uint) (int64, error)
}

type MessageRepository interface {
	Create(sessionID uint, role string, content string) error
	GetBySession(sessionID uint) ([]models.ChatMessage, error)
	CountBySession(sessionID uint) (int64, error)
	DeleteBySession(sessionID uint) error
}
