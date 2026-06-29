import { http, HttpResponse } from 'msw';
import type { SearchResponse } from '../types';

const mockSearchResponse: SearchResponse = {
  query: 'test query',
  intent: {
    destination: 'Spain',
    budget: 1500,
    traveler_type: 'family',
    direct_flight: true,
    preferences: ['beach', 'family-friendly'],
  },
  results: [
    {
      package: {
        id: 1,
        name: 'Mallorca Beach Escape',
        destination: 'Mallorca',
        country: 'Spain',
        region: 'Balearic Islands',
        description: 'Beautiful beach holiday with crystal clear waters.',
        price_eur: 799,
        duration_days: 7,
        departure_city: 'Stuttgart',
        hotel_name: 'Hotel Playa de Palma',
        hotel_stars: 4,
        meal_plan: 'all-inclusive',
        activities: ['swimming', 'snorkeling', 'beach volleyball'],
        tags: ['beach', 'family', 'nightlife'],
        flight_direct: true,
        available_from: '2026-06-01',
        available_to: '2026-10-31',
        image_url: '',
      },
      score: 0.92,
      explanation:
        'This package is a strong match because it fits your budget at EUR 799, located in Mallorca as requested, and offers a direct flight.',
    },
    {
      package: {
        id: 2,
        name: 'Costa Brava Family Fun',
        destination: 'Costa Brava',
        country: 'Spain',
        region: 'Catalonia',
        description: 'Family-friendly resort with kids clubs and water parks.',
        price_eur: 1249,
        duration_days: 10,
        departure_city: 'Munich',
        hotel_name: 'Resort Costa Brava',
        hotel_stars: 4,
        meal_plan: 'all-inclusive',
        activities: ['water park', 'kids club', 'mini golf'],
        tags: ['family', 'beach', 'kids'],
        flight_direct: true,
        available_from: '2026-06-15',
        available_to: '2026-09-15',
        image_url: '',
      },
      score: 0.85,
      explanation:
        'Great for families with kids club and water park, all-inclusive for hassle-free dining.',
    },
  ],
};

export const handlers = [
  http.post('/api/search', () => {
    return HttpResponse.json(mockSearchResponse);
  }),
];
