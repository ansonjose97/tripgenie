import { SearchInput } from './components/SearchInput';
import { IntentDisplay } from './components/IntentDisplay';
import { ComparisonTable } from './components/ComparisonTable';
import { useSearch } from './hooks/useSearch';

export function App() {
  const { results, loading, error, search } = useSearch();

  return (
    <div className="app">
      <header className="header">
        <div className="header-content">
          <h1 className="logo">
            <span className="logo-icon">&#9992;</span> TripGenie
          </h1>
          <p className="tagline">AI-powered holiday recommendations</p>
        </div>
      </header>

      <main className="main">
        <section className="search-section">
          <SearchInput onSearch={search} loading={loading} />

          {error && (
            <div className="error-banner" role="alert">
              <span className="error-icon">!</span> {error}
            </div>
          )}

          {loading && (
            <div className="loading-container">
              <div className="spinner" />
              <p>Finding your perfect holiday...</p>
            </div>
          )}
        </section>

        {results && !loading && (
          <>
            <IntentDisplay intent={results.intent} query={results.query} />
            <ComparisonTable results={results.results} />
          </>
        )}

        {!results && !loading && !error && (
          <section className="examples">
            <h2>Try asking something like:</h2>
            <div className="example-grid">
              {[
                'Warm beach in October, under 1500 EUR, direct flight from Stuttgart, good for families',
                'Romantic honeymoon in Greece, luxury hotel, 7 days',
                'Cheap all-inclusive Turkey, family with kids',
                'Adventure holiday with hiking, under 1000 EUR',
                'City break in Rome or Barcelona, long weekend',
                'Diving holiday in the Red Sea, budget friendly',
              ].map((example) => (
                <button
                  key={example}
                  className="example-button"
                  onClick={() => search(example)}
                >
                  &ldquo;{example}&rdquo;
                </button>
              ))}
            </div>
          </section>
        )}
      </main>

      <footer className="footer">
        <p>
          TripGenie &mdash; Built with Go, React, and RAG.
          Powered by AI for smarter travel recommendations.
        </p>
      </footer>
    </div>
  );
}
