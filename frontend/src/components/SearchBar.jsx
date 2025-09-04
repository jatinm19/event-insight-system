import React from "react";
import { Search, Loader2 } from "lucide-react";

function SearchBar({ query, isLoading, onChange, onSubmit, categories, selectedCategory, onCategoryChange, isCatLoading }) {
    return (
        <form onSubmit={onSubmit} className="search-form">
            <input
                type="text"
                className="search-input"
                placeholder="Enter your IT question or problem..."
                value={query}
                onChange={(e) => onChange(e.target.value)}
                disabled={isLoading}
            />
            <button
                type="submit"
                className="search-button"
                disabled={isLoading || !query.trim()}
            >
                {isLoading ? (
                    <>
                        <Loader2 className="spinner" />
                        Searching...
                    </>
                ) : (
                    <>
                        <Search size={20} />
                        Search
                    </>
                )}
            </button>
            <select
                className="search-input"
                style={{ maxWidth: 220 }}
                value={selectedCategory}
                onChange={(e) => onCategoryChange(e.target.value)}
                disabled={isCatLoading || isLoading}
                aria-label="Select category"
            >
                <option value="">Category...</option>
                {categories.map((cat) => (
                    <option key={cat} value={cat}>
                        {cat}
                    </option>
                ))}
            </select>
        </form>
    );
}

export default SearchBar;


