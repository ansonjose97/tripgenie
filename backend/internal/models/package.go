package models

import "time"

type Package struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	Destination   string    `json:"destination"`
	Country       string    `json:"country"`
	Region        string    `json:"region"`
	Description   string    `json:"description"`
	PriceEUR      float64   `json:"price_eur"`
	DurationDays  int       `json:"duration_days"`
	DepartureCity string    `json:"departure_city"`
	HotelName     string    `json:"hotel_name"`
	HotelStars    int       `json:"hotel_stars"`
	MealPlan      string    `json:"meal_plan"`
	Activities    []string  `json:"activities"`
	Tags          []string  `json:"tags"`
	FlightDirect  bool      `json:"flight_direct"`
	AvailableFrom time.Time `json:"available_from"`
	AvailableTo   time.Time `json:"available_to"`
	ImageURL      string    `json:"image_url"`
	CreatedAt     time.Time `json:"created_at"`
}

type Intent struct {
	Destination   string   `json:"destination,omitempty"`
	Budget        float64  `json:"budget,omitempty"`
	Currency      string   `json:"currency,omitempty"`
	Month         string   `json:"month,omitempty"`
	DurationDays  int      `json:"duration_days,omitempty"`
	DepartureCity string   `json:"departure_city,omitempty"`
	TravelerType  string   `json:"traveler_type,omitempty"`
	Preferences   []string `json:"preferences,omitempty"`
	DirectFlight  bool     `json:"direct_flight,omitempty"`
}

type SearchRequest struct {
	Query string `json:"query"`
}

type SearchResult struct {
	Package     Package `json:"package"`
	Score       float64 `json:"score"`
	Explanation string  `json:"explanation"`
}

type SearchResponse struct {
	Query   string         `json:"query"`
	Intent  Intent         `json:"intent"`
	Results []SearchResult `json:"results"`
}

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"db"`
}
