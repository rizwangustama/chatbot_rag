package rag

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// LLMClient handles communication with the LLM API
type LLMClient struct {
	GeminiApiKey string
	GroqApiKey   string
}

func NewLLMClient(geminiApiKey, groqApiKey string) *LLMClient {
	return &LLMClient{
		GeminiApiKey: geminiApiKey,
		GroqApiKey:   groqApiKey,
	}
}

// GenerateAnswer calls the Groq API (OpenAI compatible) to generate an answer
func (c *LLMClient) GenerateAnswer(prompt string) (string, error) {
	url := "https://api.groq.com/openai/v1/chat/completions"

	requestBody := map[string]interface{}{
		"model": "llama-3.3-70b-versatile", // Updated to supported model
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.GroqApiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Groq API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	// Extract text from OpenAI-format response
	// path: choices[0].message.content
	choices, ok := result["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}
	choice := choices[0].(map[string]interface{})
	message := choice["message"].(map[string]interface{})
	content, ok := message["content"].(string)
	if !ok {
		return "", fmt.Errorf("no content in response")
	}

	return content, nil
}

// EmbedText calls the Gemini API to get embeddings (Keep using Gemini for this)
func (c *LLMClient) EmbedText(text string) ([]float64, error) {
	// Using text-embedding-004
	url := "https://generativelanguage.googleapis.com/v1beta/models/text-embedding-004:embedContent?key=" + c.GeminiApiKey

	requestBody := map[string]interface{}{
		"content": map[string]interface{}{
			"parts": []map[string]interface{}{
				{"text": text},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gemini Embedding API request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	// path: embedding.values
	embeddingMap, ok := result["embedding"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("no embedding in response")
	}

	values, ok := embeddingMap["values"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("no values in embedding")
	}

	floatValues := make([]float64, len(values))
	for i, v := range values {
		floatValues[i] = v.(float64)
	}

	return floatValues, nil
}
