package repositories

import (
	"testing"
)

func TestSessionRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	// Create test user
	user, _ := userRepo.GetOrCreate("test@example.com")

	// Test create session
	session, err := sessionRepo.Create(user.ID, "Test Session")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if session.Title != "Test Session" {
		t.Errorf("Expected title 'Test Session', got '%s'", session.Title)
	}
	if session.UserID != user.ID {
		t.Errorf("Expected user ID %d, got %d", user.ID, session.UserID)
	}
}

func TestSessionRepository_Create_MaxLimit(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")

	// Create 5 sessions (max limit)
	for i := 0; i < 5; i++ {
		_, err := sessionRepo.Create(user.ID, "Session")
		if err != nil {
			t.Fatalf("Failed to create session %d: %v", i+1, err)
		}
	}

	// Try to create 6th session (should fail)
	_, err := sessionRepo.Create(user.ID, "Session 6")
	if err == nil {
		t.Error("Expected error when creating 6th session, got nil")
	}
}

func TestSessionRepository_GetByUser(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")

	// Create multiple sessions
	sessionRepo.Create(user.ID, "Session 1")
	sessionRepo.Create(user.ID, "Session 2")
	sessionRepo.Create(user.ID, "Session 3")

	// Get sessions
	sessions, err := sessionRepo.GetByUser(user.ID)
	if err != nil {
		t.Fatalf("GetByUser failed: %v", err)
	}
	if len(sessions) != 3 {
		t.Errorf("Expected 3 sessions, got %d", len(sessions))
	}
}

func TestSessionRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")
	session, _ := sessionRepo.Create(user.ID, "Test Session")

	// Delete session
	err := sessionRepo.Delete(session.ID)
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// Verify deletion
	_, err = sessionRepo.GetByID(session.ID)
	if err == nil {
		t.Error("Expected error when getting deleted session, got nil")
	}
}

func TestSessionRepository_UpdateTitle(t *testing.T) {
	db := setupTestDB(t)
	userRepo := NewUserRepository(db)
	sessionRepo := NewSessionRepository(db)

	user, _ := userRepo.GetOrCreate("test@example.com")
	session, _ := sessionRepo.Create(user.ID, "Old Title")

	// Update title
	newTitle := "New Title"
	err := sessionRepo.UpdateTitle(session.ID, newTitle)
	if err != nil {
		t.Fatalf("UpdateTitle failed: %v", err)
	}

	// Verify update
	updated, _ := sessionRepo.GetByID(session.ID)
	if updated.Title != newTitle {
		t.Errorf("Expected title '%s', got '%s'", newTitle, updated.Title)
	}
}
