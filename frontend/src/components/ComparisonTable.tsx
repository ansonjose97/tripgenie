import { useState } from 'react';
import type { SearchResult } from '../types';
import { PackageCard } from './PackageCard';

interface ComparisonTableProps {
  results: SearchResult[];
}

type SortKey = 'score' | 'price' | 'stars' | 'duration';

export function ComparisonTable({ results }: ComparisonTableProps) {
  const [sortBy, setSortBy] = useState<SortKey>('score');
  const [viewMode, setViewMode] = useState<'cards' | 'table'>('cards');

  const sorted = [...results].sort((a, b) => {
    switch (sortBy) {
      case 'score':
        return b.score - a.score;
      case 'price':
        return a.package.price_eur - b.package.price_eur;
      case 'stars':
        return b.package.hotel_stars - a.package.hotel_stars;
      case 'duration':
        return a.package.duration_days - b.package.duration_days;
      default:
        return 0;
    }
  });

  return (
    <section className="results-section">
      <div className="results-header">
        <h2>{results.length} packages found</h2>
        <div className="results-controls">
          <select
            value={sortBy}
            onChange={(e) => setSortBy(e.target.value as SortKey)}
            className="sort-select"
            aria-label="Sort results by"
          >
            <option value="score">Best match</option>
            <option value="price">Lowest price</option>
            <option value="stars">Highest rating</option>
            <option value="duration">Shortest trip</option>
          </select>
          <div className="view-toggle">
            <button
              className={`view-btn ${viewMode === 'cards' ? 'active' : ''}`}
              onClick={() => setViewMode('cards')}
              aria-label="Card view"
            >
              &#9638;
            </button>
            <button
              className={`view-btn ${viewMode === 'table' ? 'active' : ''}`}
              onClick={() => setViewMode('table')}
              aria-label="Table view"
            >
              &#9776;
            </button>
          </div>
        </div>
      </div>

      {viewMode === 'cards' ? (
        <div className="results-grid">
          {sorted.map((result) => (
            <PackageCard key={result.package.id} result={result} />
          ))}
        </div>
      ) : (
        <div className="table-wrapper">
          <table className="results-table">
            <thead>
              <tr>
                <th>Match</th>
                <th>Package</th>
                <th>Destination</th>
                <th>Price</th>
                <th>Duration</th>
                <th>Hotel</th>
                <th>Meal Plan</th>
                <th>Flight</th>
                <th>Why it fits</th>
              </tr>
            </thead>
            <tbody>
              {sorted.map((result) => (
                <tr key={result.package.id}>
                  <td>
                    <span className="match-badge">
                      {Math.round(result.score * 100)}%
                    </span>
                  </td>
                  <td className="pkg-name">{result.package.name}</td>
                  <td>
                    {result.package.destination}, {result.package.country}
                  </td>
                  <td className="pkg-price">EUR {result.package.price_eur}</td>
                  <td>{result.package.duration_days} days</td>
                  <td>
                    {result.package.hotel_name}{' '}
                    {'*'.repeat(result.package.hotel_stars)}
                  </td>
                  <td>{result.package.meal_plan}</td>
                  <td>{result.package.flight_direct ? 'Direct' : 'Connecting'}</td>
                  <td className="pkg-explanation">{result.explanation}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
