# Running Tests

## Run All Tests
```bash
cd backend
go test ./...
```

## Run Tests with Coverage
```bash
go test ./... -cover
```

## Run Tests with Verbose Output
```bash
go test ./... -v
```

## Run Specific Package Tests
```bash
# Repository tests
go test ./internal/repositories -v

# RAG tests
go test ./rag -v
```

## Generate Coverage Report
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## Test Structure

### Repository Tests (`internal/repositories/*_test.go`)
- `user_repository_test.go`: User CRUD operations
- `session_repository_test.go`: Session management, max limit validation
- `message_repository_test.go`: Message storage and retrieval

### RAG Tests (`rag/rag_test.go`)
- Cosine similarity calculations
- Text chunking with overlap
- Session isolation for vector stores

## Test Coverage

Current test coverage:
- ✅ User Repository: Create, Get, GetOrCreate
- ✅ Session Repository: Create (with limit), Get, Delete, Update
- ✅ Message Repository: Create, Get, Count, Delete
- ✅ RAG Service: Similarity, Chunking, Session Isolation

## Mock Data

Tests use in-memory SQLite (`:memory:`) for fast, isolated testing.

## CI/CD Integration

Add to your CI pipeline:
```yaml
- name: Run Tests
  run: |
    cd backend
    go test ./... -v -cover
```

## Future Test Additions

- [ ] Handler tests with HTTP mocking
- [ ] Service layer tests with repository mocks
- [ ] Integration tests
- [ ] E2E tests
