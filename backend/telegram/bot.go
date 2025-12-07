package telegram

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/rs/zerolog/log"

	"rag_chatbot_go/internal/repositories"
	"rag_chatbot_go/internal/services"
	"rag_chatbot_go/rag"
)

type Bot struct {
	api          *tgbotapi.BotAPI
	userRepo     repositories.UserRepository
	sessionRepo  repositories.SessionRepository
	chatService  *services.ChatService
	ragService   *rag.RAGService
	userSessions map[int64]uint // telegramUserID -> sessionID
}

func NewBot(
	token string,
	userRepo repositories.UserRepository,
	sessionRepo repositories.SessionRepository,
	chatService *services.ChatService,
	ragService *rag.RAGService,
) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}

	bot.Debug = false
	log.Info().Str("username", bot.Self.UserName).Msg("Telegram bot authorized")

	return &Bot{
		api:          bot,
		userRepo:     userRepo,
		sessionRepo:  sessionRepo,
		chatService:  chatService,
		ragService:   ragService,
		userSessions: make(map[int64]uint),
	}, nil
}

func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	log.Info().Msg("Telegram bot started, waiting for messages...")

	for update := range updates {
		if update.Message == nil {
			continue
		}

		go b.handleMessage(update.Message)
	}
}

func (b *Bot) handleMessage(msg *tgbotapi.Message) {
	// Handle /start command
	if msg.IsCommand() && msg.Command() == "start" {
		b.handleStart(msg)
		return
	}

	// Handle document (PDF)
	if msg.Document != nil {
		b.handleDocument(msg)
		return
	}

	// Handle text message (chat query)
	if msg.Text != "" {
		b.handleTextMessage(msg)
		return
	}
}

func (b *Bot) handleStart(msg *tgbotapi.Message) {
	welcome := `👋 Welcome to RAG Chatbot!

I can answer questions based on PDF documents you upload.

📚 How to use:
1. Upload a PDF document (click 📎 → Document)
2. Wait for confirmation
3. Ask me questions about the PDF
4. I'll answer using the document content

Let's get started! Upload a PDF to begin.`

	b.sendMessage(msg.Chat.ID, welcome)
}

func (b *Bot) handleDocument(msg *tgbotapi.Message) {
	// Check if PDF
	if !strings.HasSuffix(strings.ToLower(msg.Document.FileName), ".pdf") {
		b.sendMessage(msg.Chat.ID, "❌ Please send PDF files only.")
		return
	}

	b.sendMessage(msg.Chat.ID, "⏳ Processing PDF, please wait...")

	// Get or create user and session
	email, sessionID := b.getOrCreateUserSession(msg.From.ID)

	// Download file
	fileURL, err := b.api.GetFileDirectURL(msg.Document.FileID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get file URL")
		b.sendMessage(msg.Chat.ID, "❌ Error downloading file")
		return
	}

	localPath, err := b.downloadFile(fileURL, msg.Document.FileName)
	if err != nil {
		log.Error().Err(err).Msg("Failed to download file")
		b.sendMessage(msg.Chat.ID, "❌ Error downloading file")
		return
	}

	// Process PDF
	err = b.ragService.IngestPDF(sessionID, localPath)
	if err != nil {
		log.Error().Err(err).Msg("Failed to process PDF")
		b.sendMessage(msg.Chat.ID, "❌ Error processing PDF: "+err.Error())
		return
	}

	// Clean up temp file
	os.Remove(localPath)

	successMsg := fmt.Sprintf("✅ PDF \"%s\" uploaded successfully!\n\nYou can now ask me questions about it.", msg.Document.FileName)
	b.sendMessage(msg.Chat.ID, successMsg)

	log.Info().
		Str("user", email).
		Str("filename", msg.Document.FileName).
		Uint("session_id", sessionID).
		Msg("PDF processed via Telegram")
}

func (b *Bot) handleTextMessage(msg *tgbotapi.Message) {
	// Get or create user and session
	email, sessionID := b.getOrCreateUserSession(msg.From.ID)

	// Send typing indicator
	typing := tgbotapi.NewChatAction(msg.Chat.ID, tgbotapi.ChatTyping)
	b.api.Send(typing)

	// Process with RAG
	answer, err := b.ragService.AnswerQuery(sessionID, msg.Text)
	if err != nil {
		log.Error().Err(err).Msg("RAG query error")
		b.sendMessage(msg.Chat.ID, "❌ Error generating answer")
		return
	}

	// Save messages
	go func() {
		b.chatService.SaveMessage(email, sessionID, "user", msg.Text)
		b.chatService.SaveMessage(email, sessionID, "bot", answer)
	}()

	// Send response (handle long messages)
	b.sendLongMessage(msg.Chat.ID, answer)

	log.Info().
		Str("user", email).
		Str("query", msg.Text).
		Uint("session_id", sessionID).
		Msg("Query processed via Telegram")
}

func (b *Bot) getOrCreateUserSession(telegramUserID int64) (string, uint) {
	// Check if session exists
	if sessionID, exists := b.userSessions[telegramUserID]; exists {
		email := fmt.Sprintf("telegram_%d@bot.local", telegramUserID)
		return email, sessionID
	}

	// Create user
	email := fmt.Sprintf("telegram_%d@bot.local", telegramUserID)
	user, err := b.userRepo.GetOrCreate(email)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create user")
		return email, 0
	}

	// Create session
	session, err := b.sessionRepo.Create(user.ID, "Telegram Chat")
	if err != nil {
		log.Error().Err(err).Msg("Failed to create session")
		return email, 0
	}

	// Store session ID
	b.userSessions[telegramUserID] = session.ID

	log.Info().
		Int64("telegram_id", telegramUserID).
		Str("email", email).
		Uint("session_id", session.ID).
		Msg("Created new Telegram user session")

	return email, session.ID
}

func (b *Bot) downloadFile(url, filename string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	tempPath := filepath.Join(os.TempDir(), filename)
	out, err := os.Create(tempPath)
	if err != nil {
		return "", err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return tempPath, err
}

func (b *Bot) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown"
	b.api.Send(msg)
}

func (b *Bot) sendLongMessage(chatID int64, text string) {
	// Telegram limit: 4096 characters
	maxLen := 4000

	if len(text) <= maxLen {
		b.sendMessage(chatID, text)
		return
	}

	// Split into chunks
	for len(text) > 0 {
		chunk := text
		if len(chunk) > maxLen {
			chunk = text[:maxLen]
			text = text[maxLen:]
		} else {
			text = ""
		}
		b.sendMessage(chatID, chunk)
	}
}
