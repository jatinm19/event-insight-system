package main

import (
	"time"
)

// SearchQuery represents a user's search request
type SearchQuery struct {
	ID        string    `json:"id"`
	Query     string    `json:"query"`
	Timestamp time.Time `json:"timestamp"`
	UserIP    string    `json:"user_ip"`
}

// KnowledgeBaseArticle represents a knowledge base article
type KnowledgeBaseArticle struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Tags    []string `json:"tags"`
}

// AIResponse represents the AI-generated response
type AIResponse struct {
	SummaryAnswer    string   `json:"ai_summary_answer"`
	RelevantArticles []string `json:"ai_relevant_articles"`
	Confidence       float64  `json:"confidence"`
}

// SearchRequest represents the incoming search request
type SearchRequest struct {
	Query string `json:"query" binding:"required"`
}

// SearchResponse represents the complete search response
type SearchResponse struct {
	QueryID        string       `json:"query_id"`
	UserQuery     string       `json:"user_query"`
	AIResponse    AIResponse   `json:"ai_response"`
	Timestamp     time.Time    `json:"timestamp"`
	ProcessingTime int64        `json:"processing_time_ms"`
	FullArticles    []KnowledgeBaseArticle  `json:"fullArticles,omitempty"`
}

// SearchResult represents a stored search result
type SearchResult struct {
	ID             string       `json:"id"`
	SearchQuery    SearchQuery  `json:"search_query"`
	AIResponse     AIResponse   `json:"ai_response"`
	Timestamp     time.Time    `json:"timestamp"`
	ProcessingTime int64        `json:"processing_time_ms"`
}
