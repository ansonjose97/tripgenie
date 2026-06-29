import { useState, type FormEvent, type KeyboardEvent } from 'react';

interface SearchInputProps {
  onSearch: (query: string) => void;
  loading: boolean;
}

export function SearchInput({ onSearch, loading }: SearchInputProps) {
  const [query, setQuery] = useState('');

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (query.trim() && !loading) {
      onSearch(query.trim());
    }
  };

  const handleKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      handleSubmit(e);
    }
  };

  return (
    <form className="search-form" onSubmit={handleSubmit}>
      <div className="search-input-wrapper">
        <textarea
          className="search-input"
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="Describe your dream holiday... e.g., 'warm beach in October, under 1500 EUR, direct flight from Stuttgart, good for families'"
          rows={3}
          disabled={loading}
          aria-label="Search for holiday packages"
        />
        <button
          type="submit"
          className="search-button"
          disabled={!query.trim() || loading}
          aria-label="Search"
        >
          {loading ? (
            <span className="button-spinner" />
          ) : (
            <span className="search-icon">&#8594;</span>
          )}
        </button>
      </div>
    </form>
  );
}
