export interface Package {
  id: number;
  name: string;
  destination: string;
  country: string;
  region: string;
  description: string;
  price_eur: number;
  duration_days: number;
  departure_city: string;
  hotel_name: string;
  hotel_stars: number;
  meal_plan: string;
  activities: string[];
  tags: string[];
  flight_direct: boolean;
  available_from: string;
  available_to: string;
  image_url: string;
}

export interface Intent {
  destination?: string;
  budget?: number;
  currency?: string;
  month?: string;
  duration_days?: number;
  departure_city?: string;
  traveler_type?: string;
  preferences?: string[];
  direct_flight?: boolean;
}

export interface SearchResult {
  package: Package;
  score: number;
  explanation: string;
}

export interface SearchResponse {
  query: string;
  intent: Intent;
  results: SearchResult[];
}
