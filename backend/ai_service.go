package main

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// AIService handles AI-related operations
type AIService struct {
	// In a real implementation, this would contain API keys and client configurations
	// For simulation, we'll generate responses based on the knowledge base
}

// NewAIService creates a new AI service
func NewAIService() *AIService {
	return &AIService{}
}

// GenerateResponse simulates an AI API call to generate a response
func (ai *AIService) GenerateResponse(userQuery string, relevantArticles []KnowledgeBaseArticle) AIResponse {
	// Simulate AI processing time
	time.Sleep(100 * time.Millisecond)

	if len(relevantArticles) == 0 {
		return AIResponse{
			SummaryAnswer:    "I couldn't find any specific articles related to your query. Please try rephrasing your question or contact IT support for assistance.",
			RelevantArticles: []string{},
			Confidence:       0.0,
		}
	}

	// Generate a summary based on relevant articles
	summary := ai.generateSummary(userQuery, relevantArticles)

	// Extract relevant article titles
	var articleTitles []string
	for _, article := range relevantArticles {
		articleTitles = append(articleTitles, article.Title)
	}

	// Calculate confidence based on relevance
	confidence := ai.calculateConfidence(userQuery, relevantArticles)

	return AIResponse{
		SummaryAnswer:    summary,
		RelevantArticles: articleTitles,
		Confidence:       confidence,
	}
}

// generateSummary creates a summary based on relevant articles
func (ai *AIService) generateSummary(userQuery string, articles []KnowledgeBaseArticle) string {
	if len(articles) == 1 {
		return fmt.Sprintf("Based on the available information: %s", articles[0].Content[:200]) + "..."
	}

	// Combine information from multiple articles
	var summary strings.Builder
	summary.WriteString("Based on the available knowledge base articles, here's what I found:\n\n")

	for i, article := range articles {
		if i >= 3 { // Limit to 3 articles for summary
			break
		}
		summary.WriteString(fmt.Sprintf("• %s: %s\n", article.Title, article.Content[:80]))
		if i < len(articles)-1 && i < 2 {
			summary.WriteString("\n")
		}
	}

	return summary.String()
}

// calculateConfidence calculates how confident the AI is in its response
func (ai *AIService) calculateConfidence(userQuery string, articles []KnowledgeBaseArticle) float64 {
	query := strings.ToLower(userQuery)

	// Base confidence on number of relevant articles and query specificity
	baseConfidence := 0.5

	// Increase confidence if we have multiple relevant articles
	if len(articles) > 1 {
		baseConfidence += 0.2
	}

	// Increase confidence if query matches article titles exactly
	for _, article := range articles {
		title := strings.ToLower(article.Title)
		if strings.Contains(title, query) || strings.Contains(query, title) {
			baseConfidence += 0.2
			break
		}
	}

	// Add some randomness to simulate real AI behavior
	rand.Seed(time.Now().UnixNano())
	variation := (rand.Float64() - 0.5) * 0.1

	confidence := baseConfidence + variation
	if confidence > 1.0 {
		confidence = 1.0
	} else if confidence < 0.0 {
		confidence = 0.0
	}

	return confidence
}

// SimulateAPIError simulates occasional API failures for testing
func (ai *AIService) SimulateAPIError() bool {
	rand.Seed(time.Now().UnixNano())
	return rand.Float64() < 0.05 // 5% chance of error
}
