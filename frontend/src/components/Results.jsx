import React from "react";

function Results({ searchResult, onArticleClick }) {
    if (!searchResult) return null;

    return (
        <div className="results-container">
            <div className="results-header">
                <h2 className="results-title">Search Results</h2>
                <div className="confidence-badge">
                    Confidence: {Math.round(searchResult.ai_response.confidence * 100)}%
                </div>
            </div>

            <div className="ai-summary">
                <h3>AI Summary</h3>
                <p>{searchResult.ai_response.ai_summary_answer}</p>
            </div>

            {searchResult.ai_response.ai_relevant_articles.length > 0 && (
                <div className="relevant-articles">
                    <h3 className="articles-title">Relevant Articles</h3>
                    <div className="article-list">
                        {searchResult.ai_response.ai_relevant_articles.map((articleTitle, index) => {
                            const fullArticle = searchResult.fullArticles?.find(
                                (a) => a.title === articleTitle
                            );
                            const identifier = fullArticle?.id || articleTitle;

                            return (
                                <div
                                    key={index}
                                    className="article-item"
                                    onClick={() => onArticleClick(identifier)}
                                >
                                    <h4 className="article-title">{articleTitle}</h4>
                                    <p className="article-preview">
                                        Click to view full article content...
                                    </p>
                                </div>
                            );
                        })}
                    </div>
                </div>
            )}

            <div style={{ marginTop: "20px", fontSize: "14px", color: "#666" }}>
                <p>Query ID: {searchResult.query_id}</p>
                <p>Processing time: {searchResult.processing_time_ms}ms</p>
            </div>
        </div>
    );
}

export default Results;


