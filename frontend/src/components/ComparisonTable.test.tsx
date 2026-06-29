import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, it, expect } from 'vitest';
import { ComparisonTable } from './ComparisonTable';
import type { SearchResult } from '../types';

const mockResults: SearchResult[] = [
  {
    package: {
      id: 1,
      name: 'Cheap Package',
      destination: 'Mallorca',
      country: 'Spain',
      region: 'Balearic',
      description: 'Budget option.',
      price_eur: 499,
      duration_days: 5,
      departure_city: 'Stuttgart',
      hotel_name: 'Hotel A',
      hotel_stars: 3,
      meal_plan: 'half-board',
      activities: [],
      tags: ['budget'],
      flight_direct: true,
      available_from: '2026-06-01',
      available_to: '2026-10-31',
      image_url: '',
    },
    score: 0.7,
    explanation: 'Affordable option.',
  },
  {
    package: {
      id: 2,
      name: 'Luxury Package',
      destination: 'Santorini',
      country: 'Greece',
      region: 'Cyclades',
      description: 'Luxury option.',
      price_eur: 1999,
      duration_days: 7,
      departure_city: 'Frankfurt',
      hotel_name: 'Hotel B',
      hotel_stars: 5,
      meal_plan: 'bed-and-breakfast',
      activities: [],
      tags: ['luxury'],
      flight_direct: false,
      available_from: '2026-05-01',
      available_to: '2026-10-31',
      image_url: '',
    },
    score: 0.9,
    explanation: 'Premium experience.',
  },
];

describe('ComparisonTable', () => {
  it('renders result count', () => {
    render(<ComparisonTable results={mockResults} />);
    expect(screen.getByText('2 packages found')).toBeInTheDocument();
  });

  it('renders all packages in card view', () => {
    render(<ComparisonTable results={mockResults} />);
    expect(screen.getByText('Cheap Package')).toBeInTheDocument();
    expect(screen.getByText('Luxury Package')).toBeInTheDocument();
  });

  it('switches to table view', async () => {
    const user = userEvent.setup();
    render(<ComparisonTable results={mockResults} />);

    await user.click(screen.getByRole('button', { name: /table view/i }));
    expect(screen.getByRole('table')).toBeInTheDocument();
  });

  it('has sort dropdown', () => {
    render(<ComparisonTable results={mockResults} />);
    expect(screen.getByRole('combobox', { name: /sort/i })).toBeInTheDocument();
  });
});
