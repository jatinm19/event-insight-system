import React from "react";

function CategoryResults({ results, onArticleClick }) {
    if (!results) return null;
    return (
        <div className="results-container" style={{ marginTop: "20px" }}>
            <div className="results-header">
                <h2 className="results-title">Articles for: “{results.keyword}”</h2>
                <div className="confidence-badge">{results.count} found</div>
            </div>
            <div className="article-list">
                {results.articles.map((a) => (
                    <div
                        key={a.id}
                        className="article-item"
                        onClick={() => onArticleClick(a.id)}
                    >
                        <h4 className="article-title">{a.title}</h4>
                        <p className="article-preview">Click to view full article content...</p>
                    </div>
                ))}
            </div>
        </div>
    );
}

export default CategoryResults;


