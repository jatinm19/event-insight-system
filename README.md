# Event-to-Insight System

A full-stack "Event-to-Insight" system where user search queries (events) are processed through AI to generate intelligent insights from a knowledge base. Built with **Golang backend** and **React frontend**.

- **AI-Powered Search**: Intelligent query processing with simulated AI responses
- **Knowledge Base**: 8 pre-loaded IT troubleshooting articles
- **Real-time Results**: Instant search with confidence scoring
- **Modern UI**: Beautiful, responsive React frontend
- **RESTful API**: Clean Go backend with comprehensive testing
- **CORS Support**: Frontend-backend communication ready


```
event-insight-system/
├── backend/                 # Go backend service
│   ├── main.go             # Application entry point
│   ├── models.go           # Data structures
│   ├── knowledge_base.go   # Knowledge base service
│   ├── ai_service.go       # AI integration service
│   ├── search_service.go   # Main search logic
│   ├── search_service_test.go # Comprehensive tests
│   ├── go.mod              # Go dependencies
│   ├── env.example         # Environment configuration
│   └── README.md           # Backend documentation
├── frontend/               # React frontend
│   ├── src/
│   │   ├── App.js          # Main application component
│   │   ├── App.css         # Component styles
│   │   ├── index.js        # React entry point
│   │   └── index.css       # Global styles
│   ├── public/             # Static assets
│   ├── package.json        # Node dependencies
│   └── README.md           # Frontend documentation
└── README.md               # This file
```

### Backend
- **Go 1.21+**: High-performance backend language
- **Gin**: Fast HTTP web framework
- **Testify**: Testing framework
- **Godotenv**: Environment configuration

### Frontend
- **React 18**: Modern React with hooks
- **CSS3**: Custom styling with animations
- **Lucide React**: Beautiful icons
- **Fetch API**: HTTP communication

## Prerequisites

- **Go 1.21** or higher
- **Node.js 16** or higher
- **Git** for version control

## Quick Start

### 1. Clone and Setup

```bash
# Navigate to your workspace
cd /path/to/your/workspace

# The system is already created in event-insight-system/
cd event-insight-system
```

### 2. Start the Backend

```bash
cd backend

# Install Go dependencies
go mod tidy

# Run the application
go run .

# The backend will start on http://localhost:8080
```

### 3. Start the Frontend

```bash
# Open a new terminal
cd frontend

# Install Node dependencies
npm install

# Start the development server
npm start

# The frontend will open on http://localhost:3000
```

### 4. Test the System

1. Open your browser to `http://localhost:3000`
2. Type an IT question like "password reset" or "network issues"
3. Click Search to see AI-generated insights
4. Click on article titles to view full content

## Configuration

### Backend Environment Variables

Copy the example environment file:
```bash
cd backend
cp env.example .env
```

Edit `.env` to customize:
- Server port
- AI API keys (for future real integration)
- Database settings (for future implementation)

### Frontend Configuration

The frontend automatically proxies API calls to `localhost:8080` in development. For production, update the API base URL in the fetch calls.

## 🧪 Testing

### Backend Tests

```bash
cd backend

# Run all tests
go test ./...

# Run with verbose output
go test -v ./...

# Run with coverage
go test -cover ./...
```

### Frontend Tests

```bash
cd frontend

# Run tests
npm test

# Run tests in watch mode
npm test -- --watch
```

## API Documentation

### POST /api/search-query

Submit a search query and receive AI-generated insights.

**Request:**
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

Health check endpoint for monitoring.

## Knowledge Base Articles

The system includes 8 IT troubleshooting articles:

1. **How to Reset Windows Password** - Windows password recovery
2. **Network Connection Issues** - Network troubleshooting
3. **Printer Not Working** - Printer setup and troubleshooting
4. **Email Configuration** - Email client setup
5. **Software Installation Problems** - Software installation issues
6. **Slow Computer Performance** - Performance optimization
7. **Backup and Recovery** - Data protection strategies
8. **VPN Connection Issues** - VPN troubleshooting

## Future Enhancements

### Backend
- **Real AI Integration**: OpenAI, Groq, or Gemini API
- **Database Persistence**: PostgreSQL/MySQL for search history
- **User Authentication**: JWT-based user management
- **Advanced Search**: Fuzzy search and relevance scoring
- **Analytics**: Query tracking and insights

### Frontend
- **Search History**: Previous searches display
- **Favorites**: Bookmark articles
- **Advanced Filters**: Category and tag filtering
- **Dark Mode**: Theme switching
- **Offline Support**: Service worker implementation

## Troubleshooting

### Common Issues

1. **Backend won't start**
   - Check if port 8080 is available
   - Verify Go installation: `go version`
   - Run `go mod tidy` to install dependencies

2. **Frontend won't start**
   - Check if port 3000 is available
   - Verify Node.js installation: `node --version`
   - Run `npm install` to install dependencies

3. **API calls fail**
   - Ensure backend is running on port 8080
   - Check CORS configuration
   - Verify proxy settings in package.json

### Logs

Backend logs are displayed in the terminal. Check for:
- Server startup messages
- Search query processing
- Error messages

## Development

### Adding New Features

1. **Backend**: Add new services in the `backend/` directory
2. **Frontend**: Create new components in `frontend/src/`
3. **Testing**: Write tests for new functionality
4. **Documentation**: Update relevant README files

### Code Style

- **Go**: Follow Go formatting standards (`go fmt`)
- **React**: Use functional components with hooks
- **CSS**: Follow BEM methodology for class naming

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Submit a pull request


## Support

For issues and questions:
1. Check the troubleshooting section
2. Review the API documentation
3. Check the individual README files in backend/ and frontend/
4. Open an issue in the repository

---

