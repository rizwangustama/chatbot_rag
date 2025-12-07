package repositories

import (
	"rag_chatbot_go/internal/models"

	"gorm.io/gorm"
)

type messageRepository struct {
	db *gorm.DB
}

func NewMessageRepository(db *gorm.DB) MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Create(sessionID uint, role string, content string) error {
	msg := models.ChatMessage{
		SessionID: sessionID,
		Role:      role,
		Content:   content,
	}
	return r.db.Create(&msg).Error
}

func (r *messageRepository) GetBySession(sessionID uint) ([]models.ChatMessage, error) {
	var messages []models.ChatMessage
	err := r.db.Where("session_id = ?", sessionID).Order("created_at asc").Find(&messages).Error
	return messages, err
}

func (r *messageRepository) CountBySession(sessionID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.ChatMessage{}).Where("session_id = ?", sessionID).Count(&count).Error
	return count, err
}

func (r *messageRepository) DeleteBySession(sessionID uint) error {
	return r.db.Where("session_id = ?", sessionID).Delete(&models.ChatMessage{}).Error
}
