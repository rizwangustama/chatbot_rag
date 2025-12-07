package rag

import (
	"fmt"
	"log"
	"math"
	"sort"
	"strings"
	"sync"

	"github.com/ledongthuc/pdf"
)

type DocumentChunk struct {
	Text      string
	Embedding []float64
}

type RAGService struct {
	Client        *LLMClient
	SessionChunks map[uint][]DocumentChunk // sessionID -> chunks
	mu            sync.RWMutex
}

func NewRAGService(geminiApiKey, groqApiKey string) *RAGService {
	return &RAGService{
		Client:        NewLLMClient(geminiApiKey, groqApiKey),
		SessionChunks: make(map[uint][]DocumentChunk),
	}
}

func (s *RAGService) IngestPDF(sessionID uint, filePath string) error {
	content, err := readPdf(filePath)
	if err != nil {
		return err
	}

	// Simple chunking by paragraph or length
	// For simplicity, let's chunk by 500 characters overlap 50
	chunks := chunkText(content, 1000, 100)

	var documentChunks []DocumentChunk

	for _, text := range chunks {
		if strings.TrimSpace(text) == "" {
			continue
		}
		embedding, err := s.Client.EmbedText(text)
		if err != nil {
			log.Printf("Error embedding chunk: %v", err)
			continue
		}
		documentChunks = append(documentChunks, DocumentChunk{
			Text:      text,
			Embedding: embedding,
		})
	}

	// Store chunks for this session
	s.mu.Lock()
	s.SessionChunks[sessionID] = documentChunks
	s.mu.Unlock()

	log.Printf("Ingested %d chunks for session %d", len(documentChunks), sessionID)
	return nil
}

func (s *RAGService) AnswerQuery(sessionID uint, query string) (string, error) {
	// 1. Embed Query
	queryEmb, err := s.Client.EmbedText(query)
	if err != nil {
		return "", err
	}

	// 2. Get chunks for this session
	s.mu.RLock()
	chunks, exists := s.SessionChunks[sessionID]
	s.mu.RUnlock()

	if !exists || len(chunks) == 0 {
		return "No document uploaded for this session. Please upload a PDF first.", nil
	}

	// 3. Retrieve Top Chunks
	type result struct {
		Text  string
		Score float64
	}
	var results []result

	for _, chunk := range chunks {
		score := cosineSimilarity(queryEmb, chunk.Embedding)
		results = append(results, result{chunk.Text, score})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	topK := 3
	if len(results) < topK {
		topK = len(results)
	}

	context := ""
	for i := 0; i < topK; i++ {
		context += results[i].Text + "\n---\n"
	}

	// 3. Generate Answer
	prompt := fmt.Sprintf(`You are a smart and helpful teaching assistant.
	
Your task is to answer the user's question or solve the problem they present.
Use the provided Context from the uploaded document as the primary source of information (e.g., to read the question or understand the topic).

However, you should use your own knowledge and reasoning capabilities to:
1. Solve math problems, coding challenges, or logical puzzles found in the context.
2. Explain concepts that are mentioned but not fully explained in the context.
3. If the context contains a question, provide the answer and explain the steps.
4. When using mathematical notation (like equations, square roots, etc.), ALWAYS explain what they mean in plain, simple Indonesian so the user is not confused. For example, explicitly say "akar kuadrat dari..." or "pangkat dua dari...".

If the context is completely irrelevant to the question, you may use your general knowledge to answer, but please mention that the information is not from the document.

Context:
%s

Question: %s`, context, query)
	return s.Client.GenerateAnswer(prompt)
}

func readPdf(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var totalText strings.Builder
	for pageIndex := 1; pageIndex <= r.NumPage(); pageIndex++ {
		p := r.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			continue
		}
		totalText.WriteString(text)
	}
	return totalText.String(), nil
}

func chunkText(text string, chunkSize int, overlap int) []string {
	var chunks []string
	runes := []rune(text)

	if len(runes) <= chunkSize {
		return []string{text}
	}

	for i := 0; i < len(runes); i += (chunkSize - overlap) {
		end := i + chunkSize
		if end > len(runes) {
			end = len(runes)
		}
		chunks = append(chunks, string(runes[i:end]))
	}
	return chunks
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) {
		return 0
	}
	var dotProduct, normA, normB float64
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
