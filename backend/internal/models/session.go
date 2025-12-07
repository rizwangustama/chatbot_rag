package models

import "time"

type ChatSession struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"index"`
	Title     string
	CreatedAt time.Time
}
