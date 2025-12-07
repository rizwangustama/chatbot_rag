package repositories

import (
	"testing"

	"rag_chatbot_go/internal/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	// Auto-migrate test models
	err = db.AutoMigrate(&models.User{}, &models.ChatSession{}, &models.ChatMessage{})
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return db
}

func TestUserRepository_GetOrCreate(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	email := "test@example.com"

	// Test create
	user1, err := repo.GetOrCreate(email)
	if err != nil {
		t.Fatalf("GetOrCreate failed: %v", err)
	}
	if user1.Email != email {
		t.Errorf("Expected email %s, got %s", email, user1.Email)
	}

	// Test get existing
	user2, err := repo.GetOrCreate(email)
	if err != nil {
		t.Fatalf("GetOrCreate failed on existing user: %v", err)
	}
	if user1.ID != user2.ID {
		t.Errorf("Expected same user ID, got different IDs: %d vs %d", user1.ID, user2.ID)
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)

	email := "test@example.com"

	// Create user first
	_, err := repo.GetOrCreate(email)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// Test get by email
	user, err := repo.GetByEmail(email)
	if err != nil {
		t.Fatalf("GetByEmail failed: %v", err)
	}
	if user.Email != email {
		t.Errorf("Expected email %s, got %s", email, user.Email)
	}

	// Test non-existent email
	_, err = repo.GetByEmail("nonexistent@example.com")
	if err == nil {
		t.Error("Expected error for non-existent email, got nil")
	}
}
