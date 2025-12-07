package models

import "time"

type ChatMessage struct {
	ID        uint   `gorm:"primaryKey"`
	SessionID uint   `gorm:"index"`
	Role      string // "user" or "bot"
	Content   string
	CreatedAt time.Time
}
