package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/smtp"
	"os"
	"rag_chatbot_go/internal/repositories"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

// In-memory store
// In production, use Redis.
var (
	otpStore          = make(map[string]string) // email -> code
	sessionStore      = make(map[string]string) // token -> email
	rateLimitStore    = make(map[string]int)    // ip -> request count
	rateLimitReset    = time.Now()
	otpMutex          sync.RWMutex
	googleOauthConfig *oauth2.Config
	userRepo          repositories.UserRepository // Injected from main
)

const (
	RATE_LIMIT_MAX    = 1000
	RATE_LIMIT_WINDOW = time.Hour
)

func InitAuth() {
	googleOauthConfig = &oauth2.Config{
		RedirectURL:  os.Getenv("GOOGLE_REDIRECT_URL"),
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email"},
		Endpoint:     google.Endpoint,
	}
}

func SetUserRepository(repo repositories.UserRepository) {
	userRepo = repo
}

func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// --- Helper: Standard API Response ---

type APIResponse struct {
	Status  bool        `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func RespondJSON(w http.ResponseWriter, status bool, message string, data interface{}, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(APIResponse{
		Status:  status,
		Message: message,
		Data:    data,
	})
}

// --- Google SSO ---

func HandleGoogleLogin(w http.ResponseWriter, r *http.Request) {
	url := googleOauthConfig.AuthCodeURL("state-token", oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func HandleGoogleCallback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	token, err := googleOauthConfig.Exchange(context.Background(), code)
	if err != nil {
		log.Error().Err(err).Msg("Failed to exchange token")
		RespondJSON(w, false, "Failed to exchange token", nil, http.StatusInternalServerError)
		return
	}

	resp, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get user info")
		RespondJSON(w, false, "Failed to get user info", nil, http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var userInfo map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		log.Error().Err(err).Msg("Failed to decode user info")
		RespondJSON(w, false, "Failed to decode user info", nil, http.StatusInternalServerError)
		return
	}

	// Successful login
	email := userInfo["email"].(string)
	log.Info().Str("email", email).Msg("User logged in via Google")

	// Save User to DB
	_, err = userRepo.GetOrCreate(email)
	if err != nil {
		log.Error().Err(err).Msg("Database error on Google Login")
	}

	// Create Session
	sessionToken := generateToken()
	otpMutex.Lock()
	sessionStore[sessionToken] = email
	otpMutex.Unlock()

	// Redirect to frontend with token
	http.Redirect(w, r, "http://localhost:5173/auth/callback?email="+email+"&token="+sessionToken, http.StatusTemporaryRedirect)
}

// --- Email OTP ---

func generateOTP() string {
	b := make([]byte, 3)
	rand.Read(b)
	return hex.EncodeToString(b) // 6 chars hex
}

func sendEmail(to string, code string) error {
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpEmail := os.Getenv("SMTP_EMAIL")
	smtpPassword := os.Getenv("SMTP_PASSWORD")

	if smtpHost == "" || smtpPassword == "" {
		// Fallback to Mock
		log.Warn().Msg("SMTP credentials missing. Using Mock Mode.")
		log.Info().Str("email", to).Str("otp", code).Msg("OTP Generated (Mock Email)")
		return nil
	}

	// Message
	message := []byte("Subject: Login OTP\r\n" +
		"\r\n" +
		"Your OTP code is: " + code + "\r\n")

	// Authentication via simple login
	auth := smtp.PlainAuth("", smtpEmail, smtpPassword, smtpHost)

	log.Info().Str("host", smtpHost).Str("port", smtpPort).Msg("Connecting to SMTP Server...")

	// Send
	addr := fmt.Sprintf("%s:%s", smtpHost, smtpPort)
	err := smtp.SendMail(addr, auth, smtpEmail, []string{to}, message)
	if err != nil {
		return err
	}

	log.Info().Str("email", to).Msg("OTP email sent successfully")
	return nil
}

func HandleRequestOTP(w http.ResponseWriter, r *http.Request) {
	email := r.URL.Query().Get("email")
	if email == "" {
		RespondJSON(w, false, "Email required", nil, http.StatusBadRequest)
		return
	}

	code := generateOTP()
	otpMutex.Lock()
	otpStore[email] = code
	otpMutex.Unlock()

	// Send Email (Real or Mock based on Env)
	err := sendEmail(email, code)
	if err != nil {
		log.Error().Err(err).Msg("Failed to send OTP email")
		RespondJSON(w, false, "Failed to send email", nil, http.StatusInternalServerError)
		return
	}

	RespondJSON(w, true, "OTP sent successfully", nil, http.StatusOK)
}

func HandleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondJSON(w, false, "Invalid request body", nil, http.StatusBadRequest)
		return
	}

	otpMutex.RLock()
	savedCode, exists := otpStore[req.Email]
	otpMutex.RUnlock()

	if !exists || savedCode != req.Code {
		RespondJSON(w, false, "Invalid OTP", nil, http.StatusUnauthorized)
		return
	}

	// Success
	log.Info().Str("email", req.Email).Msg("OTP Verified")

	// Save User to DB
	_, err := userRepo.GetOrCreate(req.Email)
	if err != nil {
		log.Error().Err(err).Msg("Database error on OTP Login")
	}

	// Create Session
	sessionToken := generateToken()
	otpMutex.Lock()
	sessionStore[sessionToken] = req.Email
	otpMutex.Unlock()

	RespondJSON(w, true, "Login successful", map[string]string{
		"email": req.Email,
		"token": sessionToken,
	}, http.StatusOK)
}

// --- Rate Limiting ---

func RateLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		otpMutex.Lock()

		if time.Since(rateLimitReset) > RATE_LIMIT_WINDOW {
			rateLimitStore = make(map[string]int)
			rateLimitReset = time.Now()
		}

		if rateLimitStore[ip] >= RATE_LIMIT_MAX {
			otpMutex.Unlock() // Unlock before returning
			log.Warn().Str("ip", ip).Msg("Rate limit exceeded")
			RespondJSON(w, false, "Rate limit exceeded (50 requests/hour)", nil, http.StatusTooManyRequests)
			return
		}

		rateLimitStore[ip]++
		otpMutex.Unlock() // Unlock before processing request
		next(w, r)
	}
}

// --- Auth Middleware ---

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			RespondJSON(w, false, "Unauthorized: No token provided", nil, http.StatusUnauthorized)
			return
		}

		// Expect "Bearer <token>"
		token := ""
		fmt.Sscanf(authHeader, "Bearer %s", &token)

		otpMutex.RLock()
		email, exists := sessionStore[token]
		otpMutex.RUnlock()

		if !exists {
			log.Warn().Msg("Invalid session token")
			RespondJSON(w, false, "Unauthorized: Invalid token", nil, http.StatusUnauthorized)
			return
		}

		log.Debug().Str("email", email).Msg("Auth successful")

		// Add email to context
		ctx := context.WithValue(r.Context(), "user_email", email)
		next(w, r.WithContext(ctx))
	}
}
