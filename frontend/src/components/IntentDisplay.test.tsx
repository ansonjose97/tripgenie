import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import { IntentDisplay } from './IntentDisplay';

describe('IntentDisplay', () => {
  it('renders intent tags', () => {
    render(
      <IntentDisplay
        intent={{
          destination: 'Spain',
          budget: 1500,
          traveler_type: 'family',
          direct_flight: true,
        }}
        query="beach in Spain"
      />,
    );

    expect(screen.getByText('Destination: Spain')).toBeInTheDocument();
    expect(screen.getByText('Budget: EUR 1500')).toBeInTheDocument();
    expect(screen.getByText('Type: family')).toBeInTheDocument();
    expect(screen.getByText('Direct flight')).toBeInTheDocument();
  });

  it('renders the original query', () => {
    render(
      <IntentDisplay
        intent={{ destination: 'Greece' }}
        query="romantic trip to Greece"
      />,
    );

    expect(screen.getByText(/romantic trip to Greece/)).toBeInTheDocument();
  });

  it('returns null when no tags', () => {
    const { container } = render(
      <IntentDisplay intent={{}} query="something" />,
    );
    expect(container.firstChild).toBeNull();
  });
});
