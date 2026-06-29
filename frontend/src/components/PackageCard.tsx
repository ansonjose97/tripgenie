import type { SearchResult } from '../types';

interface PackageCardProps {
  result: SearchResult;
}

export function PackageCard({ result }: PackageCardProps) {
  const { package: pkg, score, explanation } = result;

  return (
    <div className="package-card">
      <div className="card-header">
        <span className="match-badge">
          {Math.round(score * 100)}% match
        </span>
        <span className="card-price">EUR {pkg.price_eur}</span>
      </div>

      <h3 className="card-title">{pkg.name}</h3>
      <p className="card-location">
        {pkg.destination}, {pkg.country}
      </p>

      <div className="card-details">
        <div className="detail">
          <span className="detail-label">Duration</span>
          <span className="detail-value">{pkg.duration_days} days</span>
        </div>
        <div className="detail">
          <span className="detail-label">Hotel</span>
          <span className="detail-value">
            {pkg.hotel_name} {'*'.repeat(pkg.hotel_stars)}
          </span>
        </div>
        <div className="detail">
          <span className="detail-label">From</span>
          <span className="detail-value">{pkg.departure_city}</span>
        </div>
        <div className="detail">
          <span className="detail-label">Meals</span>
          <span className="detail-value">{pkg.meal_plan}</span>
        </div>
        <div className="detail">
          <span className="detail-label">Flight</span>
          <span className="detail-value">
            {pkg.flight_direct ? 'Direct' : 'Connecting'}
          </span>
        </div>
      </div>

      <p className="card-description">{pkg.description}</p>

      <div className="card-tags">
        {pkg.tags?.map((tag) => (
          <span key={tag} className="tag">
            {tag}
          </span>
        ))}
      </div>

      <div className="card-explanation">
        <strong>Why this fits:</strong> {explanation}
      </div>

      {pkg.activities && pkg.activities.length > 0 && (
        <div className="card-activities">
          <strong>Activities:</strong> {pkg.activities.join(', ')}
        </div>
      )}
    </div>
  );
}
