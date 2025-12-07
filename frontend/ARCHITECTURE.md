# RAG Chatbot - System Architecture & Flows

## 1. Overall System Architecture

```mermaid
graph TB
    subgraph "Frontend (Vue.js)"
        UI[User Interface]
        Login[Login.vue]
        Chat[Chat.vue]
        AuthCallback[AuthCallback.vue]
    end

    subgraph "Backend (Go)"
        subgraph "Handlers Layer"
            AuthH[Auth Handlers]
            SessionH[Session Handlers]
            ChatH[Chat Handlers]
            UploadH[Upload Handlers]
        end

        subgraph "Services Layer"
            SessionS[Session Service]
            ChatS[Chat Service]
        end

        subgraph "Repositories Layer"
            UserR[User Repository]
            SessionR[Session Repository]
            MessageR[Message Repository]
        end

        subgraph "External Services"
            RAG[RAG Service]
            Auth[Auth Module]
        end

        subgraph "Database"
            DB[(SQLite)]
        end
    end

    subgraph "External APIs"
        Google[Google OAuth]
        Gemini[Gemini API<br/>Embeddings]
        Groq[Groq API<br/>LLM Generation]
        SMTP[SMTP Server<br/>Email OTP]
    end

    UI --> Login
    UI --> Chat
    UI --> AuthCallback

    Login --> AuthH
    Chat --> SessionH
    Chat --> ChatH
    Chat --> UploadH

    AuthH --> Auth
    SessionH --> SessionS
    ChatH --> ChatS
    ChatH --> RAG
    UploadH --> RAG

    SessionS --> UserR
    SessionS --> SessionR
    SessionS --> MessageR
    ChatS --> UserR
    ChatS --> SessionR
    ChatS --> MessageR

    UserR --> DB
    SessionR --> DB
    MessageR --> DB

    Auth --> Google
    Auth --> SMTP
    Auth --> UserR

    RAG --> Gemini
    RAG --> Groq
```

## 2. Authentication Flow

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend
    participant B as Backend
    participant G as Google OAuth
    participant DB as Database

    alt Google SSO
        U->>F: Click "Login with Google"
        F->>B: GET /auth/google/login
        B->>G: Redirect to Google
        G->>U: Google Login Page
        U->>G: Enter credentials
        G->>B: Callback with code
        B->>G: Exchange code for token
        G->>B: Return user info
        B->>DB: GetOrCreateUser(email)
        DB->>B: User record
        B->>B: Generate session token
        B->>F: Redirect with token & email
        F->>F: Store in localStorage
        F->>U: Redirect to /chat
    else Email OTP
        U->>F: Enter email
        F->>B: GET /auth/request-otp?email=...
        B->>B: Generate OTP code
        B->>SMTP: Send email with OTP
        SMTP->>U: Email received
        U->>F: Enter OTP code
        F->>B: POST /auth/verify-otp
        B->>B: Validate OTP
        B->>DB: GetOrCreateUser(email)
        DB->>B: User record
        B->>B: Generate session token
        B->>F: Return token
        F->>F: Store in localStorage
        F->>U: Redirect to /chat
    end
```

## 3. Chat Session Management Flow

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend
    participant SH as Session Handler
    participant SS as Session Service
    participant SR as Session Repository
    participant DB as Database

    U->>F: Load Chat Page
    F->>SH: GET /chat/sessions
    SH->>SS: GetUserSessions(email)
    SS->>SR: GetByUser(userID)
    SR->>DB: Query sessions
    DB->>SR: Session list
    SR->>SS: Sessions
    SS->>SH: Sessions
    SH->>F: Return sessions
    F->>F: Display in sidebar

    alt Create New Session
        U->>F: Click "+" button
        F->>F: Check if < 5 sessions
        F->>SH: POST /chat/session/new
        SH->>SS: CreateSession(email, title)
        SS->>SR: Create(userID, title)
        SR->>DB: Check count < 5
        DB->>SR: OK
        SR->>DB: INSERT session
        DB->>SR: Session created
        SR->>SS: Session
        SS->>SH: Session
        SH->>F: Return session
        F->>F: Add to list & select
    end

    alt Delete Session
        U->>F: Click trash icon
        F->>F: Confirm deletion
        F->>SH: DELETE /chat/session/delete
        SH->>SS: DeleteSession(email, sessionID)
        SS->>SR: Delete(sessionID)
        SR->>DB: DELETE messages
        SR->>DB: DELETE session
        DB->>SR: OK
        SR->>SS: OK
        SS->>SH: OK
        SH->>F: Success
        F->>F: Remove from list
    end
```

## 4. PDF Upload & RAG Flow

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend
    participant UH as Upload Handler
    participant RAG as RAG Service
    participant Gemini as Gemini API

    U->>F: Select PDF file
    F->>F: Validate session exists
    F->>UH: POST /upload (file + session_id)
    UH->>UH: Save temp file
    UH->>RAG: IngestPDF(sessionID, filePath)
    RAG->>RAG: Extract text from PDF
    RAG->>RAG: Chunk text (1000 chars)
    
    loop For each chunk
        RAG->>Gemini: Embed text
        Gemini->>RAG: Embedding vector
        RAG->>RAG: Store in SessionChunks[sessionID]
    end

    RAG->>UH: Ingestion complete
    UH->>F: Success response
    F->>U: Show "PDF Ready"
```

## 5. Chat Query & Answer Flow

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend
    participant CH as Chat Handler
    participant CS as Chat Service
    participant RAG as RAG Service
    participant Gemini as Gemini API
    participant Groq as Groq API
    participant DB as Database

    U->>F: Type question & press Enter
    F->>CH: POST /chat (query + session_id)
    
    CH->>RAG: AnswerQuery(sessionID, query)
    RAG->>Gemini: Embed query
    Gemini->>RAG: Query embedding
    RAG->>RAG: Get SessionChunks[sessionID]
    RAG->>RAG: Calculate cosine similarity
    RAG->>RAG: Get top 3 chunks
    RAG->>Groq: Generate answer with context
    Groq->>RAG: Generated answer
    RAG->>CH: Answer

    par Save to Database
        CH->>CS: GetSessionMessageCount(sessionID)
        CS->>DB: Count messages
        DB->>CS: Count
        alt First message
            CS->>CS: AutoUpdateSessionTitle(query)
            CS->>DB: UPDATE session title
        end
        CS->>CS: SaveMessage("user", query)
        CS->>DB: INSERT message
        CS->>CS: SaveMessage("bot", answer)
        CS->>DB: INSERT message
    end

    CH->>F: Return answer
    F->>U: Display answer
```

## 6. Clean Architecture Layers

```mermaid
graph LR
    subgraph "Presentation Layer"
        H[Handlers<br/>HTTP Request/Response]
    end

    subgraph "Business Logic Layer"
        S[Services<br/>Business Rules]
    end

    subgraph "Data Access Layer"
        R[Repositories<br/>Database Operations]
    end

    subgraph "Domain Layer"
        M[Models<br/>User, Session, Message]
    end

    subgraph "Infrastructure"
        DB[(SQLite)]
        EXT[External APIs<br/>Gemini, Groq]
    end

    H --> S
    S --> R
    R --> M
    R --> DB
    S --> EXT

    style H fill:#e1f5ff
    style S fill:#fff4e1
    style R fill:#f0e1ff
    style M fill:#e1ffe1
```

## 7. Per-Session Vector Store Isolation

```mermaid
graph TB
    subgraph "RAG Service"
        SC[SessionChunks Map]
    end

    subgraph "Session 1"
        S1[Session ID: 1]
        PDF1[document1.pdf]
        V1[Vector Store 1]
    end

    subgraph "Session 2"
        S2[Session ID: 2]
        PDF2[document2.pdf]
        V2[Vector Store 2]
    end

    subgraph "Session 3"
        S3[Session ID: 3]
        PDF3[document3.pdf]
        V3[Vector Store 3]
    end

    SC -->|sessionID: 1| V1
    SC -->|sessionID: 2| V2
    SC -->|sessionID: 3| V3

    PDF1 --> V1
    PDF2 --> V2
    PDF3 --> V3

    S1 -.->|Isolated| V1
    S2 -.->|Isolated| V2
    S3 -.->|Isolated| V3

    style V1 fill:#e1f5ff
    style V2 fill:#fff4e1
    style V3 fill:#f0e1ff
```

## 8. Data Flow Summary

```mermaid
flowchart TD
    Start([User Opens App]) --> Login{Authenticated?}
    Login -->|No| Auth[Login Flow]
    Auth --> Google[Google SSO]
    Auth --> OTP[Email OTP]
    Google --> Token[Store Session Token]
    OTP --> Token
    
    Login -->|Yes| LoadSessions[Load Chat Sessions]
    Token --> LoadSessions
    
    LoadSessions --> HasSessions{Has Sessions?}
    HasSessions -->|No| CreateFirst[Auto-create First Session]
    HasSessions -->|Yes| ShowSessions[Display Sessions in Sidebar]
    CreateFirst --> ShowSessions
    
    ShowSessions --> UserAction{User Action}
    
    UserAction -->|New Chat| CheckLimit{< 5 Sessions?}
    CheckLimit -->|Yes| CreateSession[Create New Session]
    CheckLimit -->|No| Alert[Show Max Limit Alert]
    CreateSession --> ShowSessions
    
    UserAction -->|Delete| ConfirmDelete{Confirm?}
    ConfirmDelete -->|Yes| DeleteSession[Delete Session + Messages]
    ConfirmDelete -->|No| ShowSessions
    DeleteSession --> ShowSessions
    
    UserAction -->|Upload PDF| ValidateSession{Session Selected?}
    ValidateSession -->|No| AlertSession[Alert: Select Session]
    ValidateSession -->|Yes| UploadFile[Upload PDF + session_id]
    UploadFile --> ProcessPDF[Extract & Embed Text]
    ProcessPDF --> StoreVectors[Store in SessionChunks]
    StoreVectors --> ShowSessions
    
    UserAction -->|Send Message| SendQuery[Send Query + session_id]
    SendQuery --> EmbedQuery[Embed Query]
    EmbedQuery --> RetrieveChunks[Get Session Chunks]
    RetrieveChunks --> HasChunks{PDF Uploaded?}
    HasChunks -->|No| NoDoc[Return: Upload PDF First]
    HasChunks -->|Yes| Similarity[Calculate Similarity]
    Similarity --> TopChunks[Get Top 3 Chunks]
    TopChunks --> Generate[Generate Answer with LLM]
    Generate --> SaveMessages[Save User + Bot Messages]
    SaveMessages --> UpdateTitle{First Message?}
    UpdateTitle -->|Yes| SetTitle[Auto-set Session Title]
    UpdateTitle -->|No| DisplayAnswer[Display Answer]
    SetTitle --> DisplayAnswer
    DisplayAnswer --> ShowSessions
    
    AlertSession --> ShowSessions
    Alert --> ShowSessions
    NoDoc --> ShowSessions

    style Start fill:#90EE90
    style ShowSessions fill:#87CEEB
    style DisplayAnswer fill:#FFD700
```
