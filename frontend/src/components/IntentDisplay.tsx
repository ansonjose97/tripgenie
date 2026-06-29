import type { Intent } from '../types';

interface IntentDisplayProps {
  intent: Intent;
  query: string;
}

export function IntentDisplay({ intent, query }: IntentDisplayProps) {
  const tags: string[] = [];

  if (intent.destination) tags.push(`Destination: ${intent.destination}`);
  if (intent.budget) tags.push(`Budget: EUR ${intent.budget}`);
  if (intent.month) tags.push(`Month: ${intent.month}`);
  if (intent.departure_city) tags.push(`From: ${intent.departure_city}`);
  if (intent.traveler_type) tags.push(`Type: ${intent.traveler_type}`);
  if (intent.direct_flight) tags.push('Direct flight');
  if (intent.duration_days) tags.push(`${intent.duration_days} days`);
  if (intent.preferences?.length) {
    tags.push(...intent.preferences);
  }

  if (tags.length === 0) return null;

  return (
    <section className="intent-section">
      <h3 className="intent-title">Understood your request:</h3>
      <p className="intent-query">&ldquo;{query}&rdquo;</p>
      <div className="intent-tags">
        {tags.map((tag) => (
          <span key={tag} className="intent-tag">
            {tag}
          </span>
        ))}
      </div>
    </section>
  );
}
