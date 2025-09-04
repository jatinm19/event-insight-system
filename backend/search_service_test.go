package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestHandleSearchQuery(t *testing.T) {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)

	// Create services
	kbService := NewKnowledgeBaseService()
	aiService := NewAIService()
	searchService := NewSearchService(kbService, aiService)

	// Create router
	r := gin.New()
	r.POST("/api/search-query", searchService.HandleSearchQuery)

	tests := []struct {
		name           string
		requestBody    SearchRequest
		expectedStatus int
		checkResponse  func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "Valid search query",
			requestBody: SearchRequest{
				Query: "password reset",
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response SearchResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.NotEmpty(t, response.QueryID)
				assert.Equal(t, "password reset", response.UserQuery)
				assert.NotEmpty(t, response.AIResponse.SummaryAnswer)
				assert.True(t, len(response.AIResponse.RelevantArticles) > 0)
				assert.True(t, response.ProcessingTime > 0)
			},
		},
		{
			name: "Empty query",
			requestBody: SearchRequest{
				Query: "",
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Contains(t, response, "error")
			},
		},
		{
			name: "Query with no relevant articles",
			requestBody: SearchRequest{
				Query: "xyz123nonexistent",
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response SearchResponse
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				assert.Equal(t, 0, len(response.AIResponse.RelevantArticles))
				assert.Contains(t, response.AIResponse.SummaryAnswer, "couldn't find")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			jsonBody, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/search-query", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()

			// Serve request
			r.ServeHTTP(w, req)

			// Assertions
			assert.Equal(t, tt.expectedStatus, w.Code)
			tt.checkResponse(t, w)
		})
	}
}

func TestKnowledgeBaseService(t *testing.T) {
	kbService := NewKnowledgeBaseService()

	t.Run("GetAllArticles", func(t *testing.T) {
		articles := kbService.GetAllArticles()
		assert.Equal(t, 8, len(articles))
		assert.Equal(t, "How to Reset Windows Password", articles[0].Title)
	})

	t.Run("SearchArticles", func(t *testing.T) {
		articles := kbService.SearchArticles("password")
		assert.True(t, len(articles) > 0)
		
		// Check if the password reset article is found
		found := false
		for _, article := range articles {
			if article.Title == "How to Reset Windows Password" {
				found = true
				break
			}
		}
		assert.True(t, found, "Password reset article should be found")
	})

	t.Run("GetArticleByID", func(t *testing.T) {
		article := kbService.GetArticleByID("kb-001")
		assert.NotNil(t, article)
		assert.Equal(t, "How to Reset Windows Password", article.Title)
		
		// Test non-existent ID
		article = kbService.GetArticleByID("nonexistent")
		assert.Nil(t, article)
	})
}

func TestAIService(t *testing.T) {
	aiService := NewAIService()
	kbService := NewKnowledgeBaseService()

	t.Run("GenerateResponse with relevant articles", func(t *testing.T) {
		articles := kbService.SearchArticles("password")
		response := aiService.GenerateResponse("password reset", articles)
		
		assert.NotEmpty(t, response.SummaryAnswer)
		assert.True(t, len(response.RelevantArticles) > 0)
		assert.True(t, response.Confidence >= 0.0 && response.Confidence <= 1.0)
	})

	t.Run("GenerateResponse with no articles", func(t *testing.T) {
		response := aiService.GenerateResponse("xyz123", []KnowledgeBaseArticle{})
		
		assert.Contains(t, response.SummaryAnswer, "couldn't find")
		assert.Equal(t, 0, len(response.RelevantArticles))
		assert.Equal(t, 0.0, response.Confidence)
	})
}
