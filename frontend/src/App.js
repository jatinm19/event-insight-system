import React, { useState } from "react";
import "./App.css";
import SearchBar from "./components/SearchBar";
import ErrorBanner from "./components/ErrorBanner";
import Results from "./components/Results";
import CategoryResults from "./components/CategoryResults";
import ArticleModal from "./components/ArticleModal";
import { apiRequest } from "./utils/api";

function App() {
  const [query, setQuery] = useState("");
  const [isLoading, setIsLoading] = useState(false);
  const [searchResult, setSearchResult] = useState(null);
  const [error, setError] = useState(null);
  const [selectedArticle, setSelectedArticle] = useState(null);
  const [isArticleLoading, setIsArticleLoading] = useState(false);
  const [categories, setCategories] = useState([]);
  const [isCatLoading, setIsCatLoading] = useState(false);
  const [categoryResults, setCategoryResults] = useState(null);
  const [selectedCategory, setSelectedCategory] = useState("");
  const handleSearch = async (e) => {
    e.preventDefault();
    if (!query.trim()) return;

    setIsLoading(true);
    setError(null);
    setSearchResult(null);

    try {
      const data = await apiRequest({
        url: "/api/search-query",
        method: "POST",
        body: { query: query.trim() },
      });
      setSearchResult(data);
    } catch (err) {
      setError(err.message || "An error occurred while searching");
    } finally {
      setIsLoading(false);
    }
  };

  const handleArticleClick = async (articleIdentifier) => {
    try {
      setIsLoading(true);
      setError(null);

      const data = await apiRequest({
        url: `/api/articles/${encodeURIComponent(articleIdentifier)}`,
        method: "GET",
      });

      if (data.success && data.article) {
        setSelectedArticle(data.article);
      } else {
        throw new Error("Invalid article data received from server");
      }
    } catch (err) {
      setError(`Failed to load article: ${err.message}`);
      console.error("Error fetching article:", err);
    } finally {
      setIsLoading(false);
      setIsArticleLoading(false);
    }
  };
  const closeModal = () => {
    setSelectedArticle(null);
  };

  const loadCategories = async () => {
    try {
      setIsCatLoading(true);
      const data = await apiRequest({ url: "/api/articles/categories" });
      setCategories(data.categories || []);
    } catch (e) {
      setError(`Failed to load categories: ${e.message}`);
    } finally {
      setIsCatLoading(false);
    }
  };

  React.useEffect(() => {
    loadCategories();
  }, []);

  const handleSearchByKeyword = async (keyword) => {
    try {
      setIsLoading(true);
      setError(null);
      setCategoryResults(null);

      const data = await apiRequest({
        url: "/api/articles/search",
        query: { q: keyword },
      });
      setCategoryResults({
        keyword: data.keyword,
        articles: data.articles || [],
        count: data.count || 0,
      });
    } catch (e) {
      setError(`Failed to search articles: ${e.message}`);
    } finally {
      setIsLoading(false);
    }
  };

  const handleCategoryChange = async (e) => {
    const value = e.target.value;
    setSelectedCategory(value);
    if (value) {
      await handleSearchByKeyword(value);
    } else {
      setCategoryResults(null);
    }
  };

  const areResultsSame = (sr, cr) => {
    if (!sr || !cr) return false;
    const aiTitles = (sr.ai_response?.ai_relevant_articles || []).map((t) =>
      String(t)
        .trim()
        .toLowerCase()
    );
    const catTitles = (cr.articles || []).map((a) =>
      String(a.title)
        .trim()
        .toLowerCase()
    );
    if (aiTitles.length === 0 || catTitles.length === 0) return false;
    if (aiTitles.length !== catTitles.length) return false;
    const aiSet = new Set(aiTitles);
    for (const t of catTitles) {
      if (!aiSet.has(t)) return false;
    }
    return true;
  };

  return (
    <div className="App">
      <div className="container">
        <header className="header">
          <h1>Event-to-Insight</h1>
          <p>AI-powered IT knowledge base search system</p>
        </header>

        <div className="search-container">
          <SearchBar
            query={query}
            isLoading={isLoading}
            onChange={setQuery}
            onSubmit={handleSearch}
            categories={categories}
            selectedCategory={selectedCategory}
            onCategoryChange={(val) =>
              handleCategoryChange({ target: { value: val } })
            }
            isCatLoading={isCatLoading}
          />
        </div>

        <ErrorBanner message={error} />

        {isLoading && (
          <div className="loading">
            <div className="loading-spinner"></div>
            <p>Searching knowledge base and generating AI insights...</p>
          </div>
        )}

        <Results
          searchResult={searchResult}
          onArticleClick={handleArticleClick}
        />

        {!areResultsSame(searchResult, categoryResults) && (
          <CategoryResults
            results={categoryResults}
            onArticleClick={handleArticleClick}
          />
        )}
      </div>

      <ArticleModal
        article={selectedArticle}
        loading={isArticleLoading}
        onClose={closeModal}
      />
    </div>
  );
}

export default App;
