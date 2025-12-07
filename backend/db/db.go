package db

import (
	"fmt"
	"log"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"uniqueIndex"`
	CreatedAt time.Time
}

type ChatSession struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"index"`
	Title     string
	CreatedAt time.Time
}

type ChatMessage struct {
	ID        uint   `gorm:"primaryKey"`
	SessionID uint   `gorm:"index"`
	Role      string // "user" or "bot"
	Content   string
	CreatedAt time.Time
}

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("chatbot.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto Migrate
	err = DB.AutoMigrate(&User{}, &ChatSession{}, &ChatMessage{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database initialized and migrated")
}

// Helper functions

func GetOrCreateUser(email string) (*User, error) {
	var user User
	result := DB.FirstOrCreate(&user, User{Email: email})
	return &user, result.Error
}

// Session Management

func CreateSession(email string, title string) (*ChatSession, error) {
	var user User
	if err := DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	// Check session count
	var count int64
	DB.Model(&ChatSession{}).Where("user_id = ?", user.ID).Count(&count)
	if count >= 5 {
		return nil, fmt.Errorf("maximum 5 sessions allowed")
	}

	session := ChatSession{
		UserID: user.ID,
		Title:  title,
	}
	if err := DB.Create(&session).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

func UpdateSessionTitle(email string, sessionID uint, title string) error {
	var user User
	if err := DB.Where("email = ?", email).First(&user).Error; err != nil {
		return err
	}

	// Verify ownership and update
	result := DB.Model(&ChatSession{}).
		Where("id = ? AND user_id = ?", sessionID, user.ID).
		Update("title", title)

	return result.Error
}

func GetUserSessions(email string) ([]ChatSession, error) {
	var user User
	if err := DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	var sessions []ChatSession
	err := DB.Where("user_id = ?", user.ID).Order("created_at desc").Find(&sessions).Error
	return sessions, err
}

func DeleteSession(email string, sessionID uint) error {
	var user User
	if err := DB.Where("email = ?", email).First(&user).Error; err != nil {
		return err
	}

	// Verify ownership
	var session ChatSession
	if err := DB.Where("id = ? AND user_id = ?", sessionID, user.ID).First(&session).Error; err != nil {
		return err
	}

	// Delete messages first
	DB.Where("session_id = ?", sessionID).Delete(&ChatMessage{})
	// Delete session
	return DB.Delete(&session).Error
}

func SaveMessage(email string, sessionID uint, role string, content string) error {
	msg := ChatMessage{
		SessionID: sessionID,
		Role:      role,
		Content:   content,
	}
	return DB.Create(&msg).Error
}

func GetSessionMessages(email string, sessionID uint) ([]ChatMessage, error) {
	var user User
	if err := DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}

	// Verify session ownership
	var session ChatSession
	if err := DB.Where("id = ? AND user_id = ?", sessionID, user.ID).First(&session).Error; err != nil {
		return nil, err
	}

	var messages []ChatMessage
	err := DB.Where("session_id = ?", sessionID).Order("created_at asc").Find(&messages).Error
	return messages, err
}

func GetSessionMessageCount(sessionID uint) (int64, error) {
	var count int64
	err := DB.Model(&ChatMessage{}).Where("session_id = ?", sessionID).Count(&count).Error
	return count, err
}
