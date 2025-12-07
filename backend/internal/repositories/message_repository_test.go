package repositories

import (
	"testing"
)

func TestMessageRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)
	messageRepo := NewMessageRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")
	session, _ := sessionRepo.Create(user.ID, "Test Session")

	// Create message
	err := messageRepo.Create(session.ID, "user", "Hello, world!")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Verify message was created
	messages, _ := messageRepo.GetBySession(session.ID)
	if len(messages) != 1 {
		t.Errorf("Expected 1 message, got %d", len(messages))
	}
	if messages[0].Content != "Hello, world!" {
		t.Errorf("Expected content 'Hello, world!', got '%s'", messages[0].Content)
	}
}

func TestMessageRepository_GetBySession(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)
	messageRepo := NewMessageRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")
	session, _ := sessionRepo.Create(user.ID, "Test Session")

	// Create multiple messages
	messageRepo.Create(session.ID, "user", "Message 1")
	messageRepo.Create(session.ID, "bot", "Response 1")
	messageRepo.Create(session.ID, "user", "Message 2")

	// Get messages
	messages, err := messageRepo.GetBySession(session.ID)
	if err != nil {
		t.Fatalf("GetBySession failed: %v", err)
	}
	if len(messages) != 3 {
		t.Errorf("Expected 3 messages, got %d", len(messages))
	}

	// Verify order (should be chronological)
	if messages[0].Content != "Message 1" {
		t.Error("Messages not in chronological order")
	}
}

func TestMessageRepository_CountBySession(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)
	messageRepo := NewMessageRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")
	session, _ := sessionRepo.Create(user.ID, "Test Session")

	// Initially should be 0
	count, _ := messageRepo.CountBySession(session.ID)
	if count != 0 {
		t.Errorf("Expected count 0, got %d", count)
	}

	// Add messages
	messageRepo.Create(session.ID, "user", "Message 1")
	messageRepo.Create(session.ID, "bot", "Response 1")

	// Should be 2
	count, _ = messageRepo.CountBySession(session.ID)
	if count != 2 {
		t.Errorf("Expected count 2, got %d", count)
	}
}

func TestMessageRepository_DeleteBySession(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)
	messageRepo := NewMessageRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")
	session, _ := sessionRepo.Create(user.ID, "Test Session")

	// Create messages
	messageRepo.Create(session.ID, "user", "Message 1")
	messageRepo.Create(session.ID, "bot", "Response 1")

	// Delete all messages
	err := messageRepo.DeleteBySession(session.ID)
	if err != nil {
		t.Fatalf("DeleteBySession failed: %v", err)
	}

	// Verify deletion
	count, _ := messageRepo.CountBySession(session.ID)
	if count != 0 {
		t.Errorf("Expected count 0 after deletion, got %d", count)
	}
}
