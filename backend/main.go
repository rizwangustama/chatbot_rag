package main

import (
	"net/http"
	"os"

	"rag_chatbot_go/auth"
	_ "rag_chatbot_go/docs"
	"rag_chatbot_go/internal/handlers"
	"rag_chatbot_go/internal/models"
	"rag_chatbot_go/internal/repositories"
	"rag_chatbot_go/internal/services"
	"rag_chatbot_go/rag"
	"rag_chatbot_go/telegram"

	"github.com/glebarez/sqlite"
	"github.com/joho/godotenv"
	"github.com/rs/cors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	httpSwagger "github.com/swaggo/http-swagger"
	"gorm.io/gorm"
)

// @title           Go RAG Chatbot API
// @version         1.0
// @description     This is a RAG Chatbot server using Gemini for Embeddings and Groq for Generation.
// @host            localhost:8080
// @BasePath        /

func main() {
	// Configure Zerolog
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	geminiKey := os.Getenv("GEMINI_API_KEY")
	groqKey := os.Getenv("GROQ_API_KEY")

	if geminiKey == "" || groqKey == "" {
		if err := godotenv.Load(); err != nil {
			log.Warn().Msg("No .env file found")
		}
		geminiKey = os.Getenv("GEMINI_API_KEY")
		groqKey = os.Getenv("GROQ_API_KEY")
	}

	if geminiKey == "" {
		log.Fatal().Msg("GEMINI_API_KEY environment variable is not set")
	}
	if groqKey == "" {
		log.Fatal().Msg("GROQ_API_KEY environment variable is not set")
	}

	// Initialize Database
	db, err := gorm.Open(sqlite.Open("chatbot.db"), &gorm.Config{})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}

	// Auto Migrate
	err = db.AutoMigrate(&models.User{}, &models.ChatSession{}, &models.ChatMessage{})
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to migrate database")
	}
	log.Info().Msg("Database initialized and migrated")

	// Initialize Repositories
	userRepo := repositories.NewUserRepository(db)
	sessionRepo := repositories.NewSessionRepository(db)
	messageRepo := repositories.NewMessageRepository(db)

	// Initialize Auth (Google SSO)
	auth.InitAuth()
	auth.SetUserRepository(userRepo)

	// Initialize RAG Service
	ragService := rag.NewRAGService(geminiKey, groqKey)

	// Initialize Services
	sessionService := services.NewSessionService(userRepo, sessionRepo, messageRepo)
	chatService := services.NewChatService(userRepo, sessionRepo, messageRepo)

	// Initialize Handlers
	sessionHandler := handlers.NewSessionHandler(sessionService)
	chatHandler := handlers.NewChatHandler(chatService, ragService)
	uploadHandler := handlers.NewUploadHandler(ragService)

	// Initialize Telegram Bot
	telegramToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if telegramToken != "" {
		telegramBot, err := telegram.NewBot(
			telegramToken,
			userRepo,
			sessionRepo,
			chatService,
			ragService,
		)
		if err != nil {
			log.Error().Err(err).Msg("Failed to create Telegram bot")
		} else {
			go telegramBot.Start()
			log.Info().Msg("Telegram bot started successfully")
		}
	}

	// Setup Routes
	mux := http.NewServeMux()

	// Auth Routes
	mux.HandleFunc("/auth/google/login", auth.HandleGoogleLogin)
	mux.HandleFunc("/auth/google/callback", auth.HandleGoogleCallback)
	mux.HandleFunc("/auth/request-otp", auth.RateLimitMiddleware(auth.HandleRequestOTP))
	mux.HandleFunc("/auth/verify-otp", auth.RateLimitMiddleware(auth.HandleVerifyOTP))

	// Protected Routes (Auth + Rate Limit)
	mux.HandleFunc("/upload", auth.AuthMiddleware(auth.RateLimitMiddleware(uploadHandler.HandleUpload)))
	mux.HandleFunc("/chat", auth.AuthMiddleware(auth.RateLimitMiddleware(chatHandler.HandleChat)))

	// Session Management
	mux.HandleFunc("/chat/sessions", auth.AuthMiddleware(auth.RateLimitMiddleware(sessionHandler.GetSessions)))
	mux.HandleFunc("/chat/session/new", auth.AuthMiddleware(auth.RateLimitMiddleware(sessionHandler.CreateSession)))
	mux.HandleFunc("/chat/session/delete", auth.AuthMiddleware(auth.RateLimitMiddleware(sessionHandler.DeleteSession)))
	mux.HandleFunc("/chat/session/messages", auth.AuthMiddleware(auth.RateLimitMiddleware(chatHandler.GetSessionMessages)))

	mux.HandleFunc("/swagger/", httpSwagger.WrapHandler)

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
	})

	handler := c.Handler(mux)

	log.Info().Msg("Server starting at http://localhost:8080")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal().Err(err).Msg("Server failed to start")
	}
}
