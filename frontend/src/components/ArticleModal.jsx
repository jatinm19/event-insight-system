import React from "react";
import { X } from "lucide-react";

function ArticleModal({ article, loading, onClose }) {
    if (!article) return null;

    return (
        <div className="modal-overlay" onClick={onClose}>
            <div className="modal" onClick={(e) => e.stopPropagation()}>
                <button className="modal-close" onClick={onClose}>
                    <X size={24} />
                </button>

                {loading ? (
                    <div className="loading">
                        <div className="loading-spinner"></div>
                        <p>Loading article content...</p>
                    </div>
                ) : (
                    <>
                        <h2 className="modal-title">{article.title}</h2>
                        <div className="modal-content">
                            <p>{article.content}</p>
                            <div className="modal-tags">
                                {article.tags.map((tag, index) => (
                                    <span key={index} className="tag">
                                        {tag}
                                    </span>
                                ))}
                            </div>
                        </div>
                    </>
                )}
            </div>
        </div>
    );
}

export default ArticleModal;


