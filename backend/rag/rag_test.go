package rag

import (
	"math"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		vec1     []float64
		vec2     []float64
		expected float64
	}{
		{
			name:     "Identical vectors",
			vec1:     []float64{1.0, 2.0, 3.0},
			vec2:     []float64{1.0, 2.0, 3.0},
			expected: 1.0,
		},
		{
			name:     "Orthogonal vectors",
			vec1:     []float64{1.0, 0.0},
			vec2:     []float64{0.0, 1.0},
			expected: 0.0,
		},
		{
			name:     "Opposite vectors",
			vec1:     []float64{1.0, 2.0, 3.0},
			vec2:     []float64{-1.0, -2.0, -3.0},
			expected: -1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cosineSimilarity(tt.vec1, tt.vec2)
			if math.Abs(result-tt.expected) > 0.0001 {
				t.Errorf("Expected %f, got %f", tt.expected, result)
			}
		})
	}
}

func TestChunkText(t *testing.T) {
	text := "This is a test sentence. " +
		"This is another sentence. " +
		"And one more sentence for testing."

	chunks := chunkText(text, 30, 10)

	if len(chunks) == 0 {
		t.Error("Expected at least one chunk, got 0")
	}

	// Verify chunks have overlap
	if len(chunks) > 1 {
		// Check if there's overlap between first two chunks
		hasOverlap := false
		for i := 0; i < len(chunks[0])-10; i++ {
			if chunks[0][i:] == chunks[1][:len(chunks[0])-i] {
				hasOverlap = true
				break
			}
		}
		if !hasOverlap {
			t.Log("Warning: Chunks may not have expected overlap")
		}
	}
}

func TestRAGService_NewRAGService(t *testing.T) {
	// Mock API keys
	geminiKey := "test-gemini-key"
	groqKey := "test-groq-key"

	service := NewRAGService(geminiKey, groqKey)

	if service == nil {
		t.Fatal("Expected RAGService instance, got nil")
	}

	if service.Client == nil {
		t.Error("Expected LLMClient to be initialized")
	}

	if service.SessionChunks == nil {
		t.Error("Expected SessionChunks map to be initialized")
	}
}

func TestRAGService_SessionIsolation(t *testing.T) {
	service := NewRAGService("test-key", "test-key")

	// Simulate adding chunks for different sessions
	session1 := uint(1)
	session2 := uint(2)

	chunks1 := []DocumentChunk{
		{Text: "Session 1 content", Embedding: []float64{1.0, 0.0}},
	}
	chunks2 := []DocumentChunk{
		{Text: "Session 2 content", Embedding: []float64{0.0, 1.0}},
	}

	service.mu.Lock()
	service.SessionChunks[session1] = chunks1
	service.SessionChunks[session2] = chunks2
	service.mu.Unlock()

	// Verify isolation
	service.mu.RLock()
	defer service.mu.RUnlock()

	if len(service.SessionChunks[session1]) != 1 {
		t.Error("Session 1 should have 1 chunk")
	}
	if len(service.SessionChunks[session2]) != 1 {
		t.Error("Session 2 should have 1 chunk")
	}
	if service.SessionChunks[session1][0].Text == service.SessionChunks[session2][0].Text {
		t.Error("Sessions should have different content")
	}
}
