package repositories

import (
	"fmt"
	"rag_chatbot_go/internal/models"

	"gorm.io/gorm"
)

type sessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) Create(userID uint, title string) (*models.ChatSession, error) {
	// Check session count
	var count int64
	r.db.Model(&models.ChatSession{}).Where("user_id = ?", userID).Count(&count)
	if count >= 5 {
		return nil, fmt.Errorf("maximum 5 sessions allowed")
	}

	session := models.ChatSession{
		UserID: userID,
		Title:  title,
	}
	if err := r.db.Create(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *sessionRepository) GetByUser(userID uint) ([]models.ChatSession, error) {
	var sessions []models.ChatSession
	err := r.db.Where("user_id = ?", userID).Order("created_at desc").Find(&sessions).Error
	return sessions, err
}

func (r *sessionRepository) GetByID(sessionID uint) (*models.ChatSession, error) {
	var session models.ChatSession
	err := r.db.First(&session, sessionID).Error
	return &session, err
}

func (r *sessionRepository) UpdateTitle(sessionID uint, title string) error {
	return r.db.Model(&models.ChatSession{}).Where("id = ?", sessionID).Update("title", title).Error
}

func (r *sessionRepository) Delete(sessionID uint) error {
	return r.db.Delete(&models.ChatSession{}, sessionID).Error
}

func (r *sessionRepository) CountByUser(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.ChatSession{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}
