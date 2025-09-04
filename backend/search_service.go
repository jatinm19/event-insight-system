package main

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// SearchService coordinates search operations
type SearchService struct {
	kbService *KnowledgeBaseService
	aiService *AIService
	// In a real implementation, this would include a database service
}

// NewSearchService creates a new search service
func NewSearchService(kbService *KnowledgeBaseService, aiService *AIService) *SearchService {
	return &SearchService{
		kbService: kbService,
		aiService: aiService,
	}
}

// HandleSearchQuery handles the POST /search-query endpoint
func (s *SearchService) HandleSearchQuery(c *gin.Context) {
	startTime := time.Now()

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Get user IP for logging
	userIP := c.ClientIP()
	if userIP == "" {
		userIP = "unknown"
	}

	// Create search query
	searchQuery := SearchQuery{
		ID:        generateID(),
		Query:     req.Query,
		Timestamp: time.Now(),
		UserIP:    userIP,
	}

	// Search knowledge base for relevant articles
	relevantArticles := s.kbService.SearchArticles(req.Query)

	// Generate AI response
	aiResponse := s.aiService.GenerateResponse(req.Query, relevantArticles)

	// Calculate processing time
	processingTime := time.Since(startTime).Milliseconds()

	// Create response
	response := SearchResponse{
		QueryID:        searchQuery.ID,
		UserQuery:     req.Query,
		AIResponse:    aiResponse,
		Timestamp:     time.Now(),
		ProcessingTime: processingTime,
		FullArticles:   relevantArticles,
	}

	// Store search result (in a real app, this would go to a database)
	// searchResult := SearchResult{
	// 	ID:             searchQuery.ID,
	// 	SearchQuery:    searchQuery,
	// 	AIResponse:     aiResponse,
	// 	Timestamp:     time.Now(),
	// 	ProcessingTime: processingTime,
	// }

	// Log the search (in a real app, this would be more sophisticated)
	fmt.Printf("Search processed: %s | Query: %s | Articles found: %d | Processing time: %dms\n",
		searchQuery.ID, req.Query, len(relevantArticles), processingTime)

	// Return response
	c.JSON(http.StatusOK, response)
}

// generateID generates a unique ID for search queries
func generateID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

// GetSearchHistory returns search history (simulated)
func (s *SearchService) GetSearchHistory(c *gin.Context) {
	// In a real implementation, this would query a database
	// For now, return a mock response
	c.JSON(http.StatusOK, gin.H{
		"message": "Search history endpoint - implement with database integration",
		"status":  "not_implemented",
	})
}

// GetArticleDetails returns full article content by ID
// func (s *SearchService) GetArticleDetails(c *gin.Context) {
// 	articleID := c.Param("id")
	
// 	article := s.kbService.GetArticleByID(articleID)
// 	if article == nil {
// 		c.JSON(http.StatusNotFound, gin.H{
// 			"error": "Article not found",
// 		})
// 		return
// 	}

// 	c.JSON(http.StatusOK, article)
// }

// GetArticleDetails returns full article content by ID
func (s *SearchService) GetArticleDetails(c *gin.Context) {
    articleID := c.Param("id")
    
    // First try to find by ID
    article := s.kbService.GetArticleByID(articleID)
    
    // If not found by ID, try to find by title (for backward compatibility)
    if article == nil {
        article = s.kbService.GetArticleByTitle(articleID)
    }
    
    if article == nil {
        c.JSON(http.StatusNotFound, gin.H{
            "error": "Article not found",
            "message": "The requested article could not be found in the knowledge base",
        })
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "article": article,
    })
}

// SearchArticlesByKeyword searches articles by keyword and returns results
func (s *SearchService) SearchArticlesByKeyword(c *gin.Context) {
    keyword := c.Query("q")
    if keyword == "" {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "Search keyword is required",
        })
        return
    }
    
    articles := s.kbService.SearchArticles(keyword)
    
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "articles": articles,
        "count": len(articles),
        "keyword": keyword,
    })
}

// GetArticleCategories returns all available article categories/tags
func (s *SearchService) GetArticleCategories(c *gin.Context) {
    categories := s.kbService.GetAllCategories()
    
    c.JSON(http.StatusOK, gin.H{
        "success": true,
        "categories": categories,
        "count": len(categories),
    })
}
