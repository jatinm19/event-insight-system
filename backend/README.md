# Event-to-Insight Backend

A Go-based backend service that provides AI-powered search capabilities for IT knowledge base articles.

## Features

- **Search API**: POST `/api/search-query` endpoint for user queries
- **Knowledge Base**: Simulated in-memory knowledge base with 8 IT articles
- **AI Integration**: Simulated AI service that generates intelligent responses
- **CORS Support**: Frontend-friendly with proper CORS headers
- **Comprehensive Testing**: Unit and integration tests for all components

## Architecture

```
main.go (Entry point)
├── models.go (Data structures)
├── knowledge_base.go (Knowledge base service)
├── ai_service.go (AI integration service)
└── search_service.go (Main search logic)
```

## Setup

1. **Install Go** (version 1.21 or higher)

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Configure environment** (optional):
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

4. **Run the application**:
   ```bash
   go run .
   ```

5. **Run tests**:
   ```bash
   go test ./...
   go test -v ./...  # Verbose output
   ```

## API Endpoints

### POST /api/search-query
Accepts a user query and returns AI-generated insights.

**Request Body:**
```json
{
  "query": "password reset"
}
```

**Response:**
```json
{
  "query_id": "abc123def",
  "user_query": "password reset",
  "ai_response": {
    "ai_summary_answer": "Based on the available knowledge base articles...",
    "ai_relevant_articles": ["How to Reset Windows Password"],
    "confidence": 0.85
  },
  "timestamp": "2024-01-01T12:00:00Z",
  "processing_time_ms": 150
}
```

### GET /api/health
Health check endpoint.

## Knowledge Base Articles

The system includes 8 pre-loaded IT articles covering:
- Windows password reset
- Network connectivity issues
- Printer troubleshooting
- Email configuration
- Software installation
- Performance optimization
- Backup and recovery
- VPN connection issues

## Future Enhancements

- **Real AI API Integration**: Replace simulation with OpenAI, Groq, or Gemini
- **Database Persistence**: Store search history and results
- **User Authentication**: Add user management and search history
- **Advanced Search**: Implement fuzzy search and relevance scoring
- **Analytics**: Track popular queries and user behavior

## Testing

The application includes comprehensive tests:
- **Unit Tests**: Individual service testing
- **Integration Tests**: API endpoint testing
- **Mock Services**: Simulated AI and knowledge base for testing

Run tests with:
```bash
go test ./...
go test -v ./...
go test -cover ./...  # Coverage report
```
