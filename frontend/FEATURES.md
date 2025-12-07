# RAG Chatbot - Feature Documentation

## 🎯 Overview
RAG (Retrieval-Augmented Generation) Chatbot with multi-session support, PDF document processing, and dual authentication methods.

---

## 📱 Frontend Features (Vue.js)

### 1. **Authentication System**
- ✅ **Google SSO Login**
  - One-click login with Google account
  - OAuth 2.0 integration
  - Automatic user creation on first login

- ✅ **Email OTP Login**
  - Email-based authentication
  - 6-character OTP code
  - Real SMTP email delivery
  - Fallback to mock mode for development

### 2. **Chat Session Management**
- ✅ **Multiple Sessions (Max 5)**
  - Create up to 5 independent chat sessions
  - Each session has isolated conversation history
  - Auto-generated titles from first message
  
- ✅ **Session Sidebar**
  - Visual list of all active sessions
  - Click to switch between sessions
  - Session title displayed prominently
  - Active session highlighted

- ✅ **Session Operations**
  - **Create**: "+" button to create new session
  - **Delete**: Trash icon with confirmation dialog
  - **Switch**: Click session to load its history
  - **Auto-title**: First message becomes session title (max 50 chars)

### 3. **Chat Interface**
- ✅ **Real-time Messaging**
  - Send messages with Enter key
  - Loading indicator during processing
  - Markdown rendering for bot responses
  - Syntax highlighting for code blocks

- ✅ **Message Display**
  - User messages (right-aligned)
  - Bot responses (left-aligned)
  - Timestamp support
  - Auto-scroll to latest message

- ✅ **Rich Content Support**
  - **Math Equations**: LaTeX/MathJax rendering
  - **Code Blocks**: Syntax highlighting (highlight.js)
  - **Markdown**: Full GitHub-flavored markdown
  - **Links**: Clickable URLs

### 4. **PDF Document Upload**
- ✅ **Per-Session Upload**
  - Upload PDF specific to current session
  - Session validation before upload
  - File size limit: 10MB
  - Upload status indicator

- ✅ **Upload Feedback**
  - Progress indicator
  - Success/error messages
  - File name confirmation

### 5. **UI/UX Features**
- ✅ **Dark Mode Support**
  - Toggle between light/dark themes
  - Persistent theme preference
  - Smooth transitions

- ✅ **Responsive Design**
  - Mobile-friendly layout
  - Adaptive sidebar
  - Touch-optimized controls

- ✅ **Modern UI Components**
  - Shadcn-inspired design system
  - Tailwind CSS styling
  - Smooth animations
  - Glassmorphism effects

### 6. **State Management**
- ✅ **Session Persistence**
  - localStorage for auth tokens
  - Auto-login on page refresh
  - Session expiry handling

- ✅ **Real-time Updates**
  - Auto-refresh session list after first message
  - Immediate UI updates on actions
  - Optimistic UI updates

---

## 🔧 Backend Features (Go)

### 1. **Authentication & Authorization**
- ✅ **Google OAuth 2.0**
  - Integration with Google Identity Platform
  - Secure token exchange
  - User info retrieval

- ✅ **Email OTP System**
  - 6-character hexadecimal OTP
  - SMTP email delivery (Gmail support)
  - OTP expiration (in-memory store)
  - Rate limiting on OTP requests

- ✅ **Session Management**
  - Token-based authentication
  - Session token generation (16-byte random)
  - In-memory session store
  - Auth middleware for protected routes

- ✅ **Rate Limiting**
  - 1000 requests/hour per IP
  - Applied to sensitive endpoints
  - Automatic reset window

### 2. **Chat Session System**
- ✅ **Session CRUD Operations**
  - Create session (max 5 per user)
  - List user sessions (ordered by date)
  - Delete session (cascade delete messages)
  - Update session title

- ✅ **Session Ownership**
  - User-session association
  - Ownership verification on all operations
  - Isolated session data per user

### 3. **Message Management**
- ✅ **Message Storage**
  - SQLite database persistence
  - User/bot role distinction
  - Timestamp tracking
  - Session-based organization

- ✅ **Message Retrieval**
  - Get messages by session
  - Chronological ordering
  - Ownership verification

### 4. **RAG (Retrieval-Augmented Generation)**
- ✅ **PDF Processing**
  - Text extraction from PDF
  - Intelligent chunking (1000 chars, 100 overlap)
  - Support for multi-page documents

- ✅ **Vector Embeddings**
  - Gemini API for text embeddings
  - 768-dimensional vectors
  - Batch processing for chunks

- ✅ **Per-Session Vector Stores**
  - Isolated vector store per session
  - Thread-safe map with mutex
  - No cross-session data leakage

- ✅ **Semantic Search**
  - Cosine similarity calculation
  - Top-K retrieval (K=3)
  - Context-aware ranking

- ✅ **Answer Generation**
  - Groq API for LLM generation
  - Context injection from retrieved chunks
  - Streaming response support

### 5. **Clean Architecture**
- ✅ **Layered Design**
  - **Handlers**: HTTP request/response
  - **Services**: Business logic
  - **Repositories**: Data access
  - **Models**: Domain entities

- ✅ **Dependency Injection**
  - Interface-based repositories
  - Service composition
  - Testable components

- ✅ **Separation of Concerns**
  - Single responsibility per layer
  - Clear boundaries
  - Easy to maintain and extend

### 6. **Database (SQLite)**
- ✅ **Models**
  - `User`: Email, ID, timestamps
  - `ChatSession`: Title, user association
  - `ChatMessage`: Content, role, session link

- ✅ **GORM Integration**
  - Auto-migration
  - Relationship management
  - Query builder

- ✅ **Pure-Go Driver**
  - No CGO dependency
  - Cross-platform compatibility
  - Easy deployment

### 7. **API Documentation**
- ✅ **Swagger/OpenAPI**
  - Auto-generated docs
  - Interactive API explorer
  - Endpoint descriptions
  - Request/response schemas

### 8. **Logging & Monitoring**
- ✅ **Structured Logging (Zerolog)**
  - JSON-formatted logs
  - Log levels (Info, Error, Warn)
  - Request tracking
  - Performance monitoring

### 9. **CORS Configuration**
- ✅ **Cross-Origin Support**
  - Allowed origins: localhost:5173, localhost:3000
  - Methods: GET, POST, DELETE, OPTIONS
  - Headers: Authorization, Content-Type

### 10. **Error Handling**
- ✅ **Standardized Responses**
  - Consistent JSON format
  - Status, message, data fields
  - HTTP status codes
  - Error details

---

## 🔌 External Integrations

### 1. **Google APIs**
- Google OAuth 2.0 (Authentication)
- Gemini API (Text Embeddings)

### 2. **Groq API**
- LLM text generation
- Context-aware responses

### 3. **SMTP Server**
- Email delivery for OTP
- Gmail App Password support

---

## 🛡️ Security Features

### 1. **Authentication Security**
- Token-based session management
- Secure password handling (OAuth)
- OTP expiration

### 2. **Authorization**
- Middleware protection on sensitive routes
- User ownership verification
- Session validation

### 3. **Rate Limiting**
- IP-based throttling
- Prevents abuse
- Configurable limits

### 4. **Data Isolation**
- Per-user session isolation
- Per-session vector stores
- No cross-user data access

---

## 📊 Performance Features

### 1. **Async Operations**
- Goroutines for message saving
- Non-blocking database writes
- Concurrent embedding generation

### 2. **Efficient Storage**
- In-memory vector stores
- SQLite for persistence
- Indexed queries

### 3. **Caching**
- Session token caching
- OTP store in memory
- Rate limit counters

---

## 🎨 UI/UX Highlights

### 1. **Modern Design**
- Clean, minimalist interface
- Consistent color scheme
- Professional typography

### 2. **User Feedback**
- Loading states
- Success/error messages
- Confirmation dialogs
- Progress indicators

### 3. **Accessibility**
- Keyboard navigation
- Clear visual hierarchy
- Responsive layouts

---

## 📈 Scalability Considerations

### 1. **Current Limitations**
- In-memory session store (not production-ready)
- Single-server deployment
- No horizontal scaling

### 2. **Future Enhancements**
- Redis for session storage
- Database connection pooling
- Load balancing support
- Microservices architecture

---

## 🔄 Data Flow

1. **User Authentication** → Token Generation → Session Storage
2. **Session Creation** → Database Insert → UI Update
3. **PDF Upload** → Text Extraction → Embedding → Vector Store
4. **Chat Query** → Embedding → Similarity Search → LLM Generation → Response
5. **Message Save** → Database Insert → History Update

---

## 📝 API Endpoints Summary

### Authentication
- `GET /auth/google/login` - Initiate Google SSO
- `GET /auth/google/callback` - OAuth callback
- `GET /auth/request-otp` - Request OTP via email
- `POST /auth/verify-otp` - Verify OTP code

### Chat Sessions
- `GET /chat/sessions` - List user sessions
- `POST /chat/session/new` - Create new session
- `DELETE /chat/session/delete` - Delete session
- `GET /chat/session/messages` - Get session messages

### Chat & Upload
- `POST /chat` - Send message and get response
- `POST /upload` - Upload PDF for current session

### Documentation
- `GET /swagger/` - Swagger UI

---

## 🎯 Key Differentiators

1. **Multi-Session Support**: Unlike single-conversation chatbots
2. **Per-Session RAG**: Isolated document context per session
3. **Dual Auth**: Both Google SSO and Email OTP
4. **Clean Architecture**: Production-ready code structure
5. **Modern UI**: Shadcn-inspired design with dark mode
6. **Full-Stack Go**: Backend entirely in Go for performance

---

**Total Features**: 50+ implemented features across frontend and backend! 🚀
