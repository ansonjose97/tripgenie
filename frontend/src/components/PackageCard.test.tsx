import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import { PackageCard } from './PackageCard';
import type { SearchResult } from '../types';

const mockResult: SearchResult = {
  package: {
    id: 1,
    name: 'Mallorca Beach Escape',
    destination: 'Mallorca',
    country: 'Spain',
    region: 'Balearic Islands',
    description: 'Beautiful beach holiday.',
    price_eur: 799,
    duration_days: 7,
    departure_city: 'Stuttgart',
    hotel_name: 'Hotel Playa',
    hotel_stars: 4,
    meal_plan: 'all-inclusive',
    activities: ['swimming', 'snorkeling'],
    tags: ['beach', 'family'],
    flight_direct: true,
    available_from: '2026-06-01',
    available_to: '2026-10-31',
    image_url: '',
  },
  score: 0.92,
  explanation: 'Great match for your beach holiday.',
};

describe('PackageCard', () => {
  it('renders package name', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText('Mallorca Beach Escape')).toBeInTheDocument();
  });

  it('renders price', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText('EUR 799')).toBeInTheDocument();
  });

  it('renders match score', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText('92% match')).toBeInTheDocument();
  });

  it('renders location', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText('Mallorca, Spain')).toBeInTheDocument();
  });

  it('renders explanation', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText(/Great match for your beach holiday/)).toBeInTheDocument();
  });

  it('renders tags', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText('beach')).toBeInTheDocument();
    expect(screen.getByText('family')).toBeInTheDocument();
  });

  it('shows direct flight', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText('Direct')).toBeInTheDocument();
  });

  it('renders activities', () => {
    render(<PackageCard result={mockResult} />);
    expect(screen.getByText(/swimming, snorkeling/)).toBeInTheDocument();
  });
});
