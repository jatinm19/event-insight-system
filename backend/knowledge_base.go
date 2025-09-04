package main

import (
	"sort"
	"strings"
)

// KnowledgeBaseService handles knowledge base operations
type KnowledgeBaseService struct {
	articles []KnowledgeBaseArticle
}

// NewKnowledgeBaseService creates a new knowledge base service with sample data
func NewKnowledgeBaseService() *KnowledgeBaseService {
	articles := []KnowledgeBaseArticle{
		{
			ID:    "kb-001",
			Title: "How to Reset Windows Password",
			Content: "To reset your Windows password, you can use the built-in password reset tool. " +
				"Go to Settings > Accounts > Sign-in options > Password > Change. " +
				"Alternatively, you can use the command prompt with administrator privileges.",
			Tags: []string{"windows", "password", "reset", "troubleshooting"},
		},
		{
			ID:    "kb-002",
			Title: "Network Connection Issues",
			Content: "Common network issues include DNS problems, IP conflicts, and firewall settings. " +
				"Try running 'ipconfig /release' followed by 'ipconfig /renew' in command prompt. " +
				"Check if your firewall is blocking the connection.",
			Tags: []string{"network", "connectivity", "troubleshooting", "dns"},
		},
		{
			ID:    "kb-003",
			Title: "Printer Not Working",
			Content: "If your printer is not working, first check if it's powered on and connected. " +
				"Verify the printer driver is installed correctly. Try removing and reinstalling the printer. " +
				"Check for paper jams and ensure the printer is set as default.",
			Tags: []string{"printer", "hardware", "drivers", "troubleshooting"},
		},
		{
			ID:    "kb-004",
			Title: "Email Configuration",
			Content: "To configure email, you'll need your email provider's SMTP and IMAP settings. " +
				"Common ports are 587 for SMTP and 993 for IMAP. Enable SSL/TLS encryption. " +
				"Make sure your password and username are correct.",
			Tags: []string{"email", "configuration", "smtp", "imap"},
		},
		{
			ID:    "kb-005",
			Title: "Software Installation Problems",
			Content: "If software won't install, check if you have administrator privileges. " +
				"Verify system requirements are met. Try running the installer as administrator. " +
				"Check Windows Defender or antivirus isn't blocking the installation.",
			Tags: []string{"software", "installation", "administrator", "antivirus"},
		},
		{
			ID:    "kb-006",
			Title: "Slow Computer Performance",
			Content: "To improve computer performance, close unnecessary programs, run disk cleanup, " +
				"and defragment your hard drive. Check for malware and update drivers. " +
				"Consider upgrading RAM or switching to an SSD.",
			Tags: []string{"performance", "optimization", "maintenance", "hardware"},
		},
		{
			ID:    "kb-007",
			Title: "Backup and Recovery",
			Content: "Regular backups are essential. Use Windows Backup or third-party tools. " +
				"Store backups on external drives or cloud services. Test your recovery process. " +
				"Keep multiple backup versions.",
			Tags: []string{"backup", "recovery", "data-protection", "cloud"},
		},
		{
			ID:    "kb-008",
			Title: "VPN Connection Issues",
			Content: "VPN problems often relate to authentication or network configuration. " +
				"Verify your credentials and server settings. Check if your firewall allows VPN traffic. " +
				"Try different VPN protocols (OpenVPN, L2TP, PPTP).",
			Tags: []string{"vpn", "security", "networking", "authentication"},
		},
	}

	return &KnowledgeBaseService{
		articles: articles,
	}
}

// GetAllArticles returns all knowledge base articles
func (kb *KnowledgeBaseService) GetAllArticles() []KnowledgeBaseArticle {
	return kb.articles
}

// SearchArticles searches articles by query and returns relevant ones
func (kb *KnowledgeBaseService) SearchArticles(query string) []KnowledgeBaseArticle {
	query = strings.ToLower(query)
	var relevant []KnowledgeBaseArticle

	for _, article := range kb.articles {
		title := strings.ToLower(article.Title)
		content := strings.ToLower(article.Content)
		
		// Check if query matches title, content, or tags
		if strings.Contains(title, query) || 
		   strings.Contains(content, query) ||
		   kb.containsTag(article.Tags, query) {
			relevant = append(relevant, article)
		}
	}

	return relevant
}

// GetArticleByID returns a specific article by ID
func (kb *KnowledgeBaseService) GetArticleByID(id string) *KnowledgeBaseArticle {
	for _, article := range kb.articles {
		if article.ID == id {
			return &article
		}
	}
	return nil
}

// containsTag checks if any tag contains the query
func (kb *KnowledgeBaseService) containsTag(tags []string, query string) bool {
	for _, tag := range tags {
		if strings.Contains(strings.ToLower(tag), query) {
			return true
		}
	}
	return false
}

// GetArticleByTitle returns a specific article by title
func (kb *KnowledgeBaseService) GetArticleByTitle(title string) *KnowledgeBaseArticle {
    for _, article := range kb.articles {
        if article.Title == title {
            return &article
        }
    }
    return nil
}

// GetArticleBySlug returns a specific article by URL-friendly slug
func (kb *KnowledgeBaseService) GetArticleBySlug(slug string) *KnowledgeBaseArticle {
    for _, article := range kb.articles {
        if kb.generateSlug(article.Title) == slug {
            return &article
        }
    }
    return nil
}

// generateSlug creates a URL-friendly slug from a title
func (kb *KnowledgeBaseService) generateSlug(title string) string {
    // Convert to lowercase and replace spaces with hyphens
    slug := strings.ToLower(title)
    slug = strings.ReplaceAll(slug, " ", "-")
    // Remove special characters
    slug = strings.Map(func(r rune) rune {
        if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
            return r
        }
        return -1
    }, slug)
    return slug
}

// GetAllCategories returns a sorted list of unique tags across all articles
func (kb *KnowledgeBaseService) GetAllCategories() []string {
	seen := make(map[string]struct{})
	var categories []string

	for _, article := range kb.articles {
		for _, tag := range article.Tags {
			t := strings.ToLower(strings.TrimSpace(tag))
			if t == "" {
				continue
			}
			if _, exists := seen[t]; !exists {
				seen[t] = struct{}{}
				categories = append(categories, t)
			}
		}
	}

	sort.Strings(categories)
	return categories
}