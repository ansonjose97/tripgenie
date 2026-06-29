package llm

import (
	"context"
	"fmt"
	"strings"

	"github.com/ansonjose97/tripgenie/internal/models"
)

// MockProvider is a deterministic LLM provider that uses keyword matching
// to parse intent and generate explanations. No API key required.
type MockProvider struct{}

func NewMockProvider() *MockProvider {
	return &MockProvider{}
}

func (m *MockProvider) Name() string {
	return "mock"
}

func (m *MockProvider) ParseIntent(_ context.Context, query string) (*models.Intent, error) {
	q := strings.ToLower(query)
	intent := &models.Intent{
		Currency: "EUR",
	}

	// Destination extraction
	destinations := map[string]string{
		"spain": "Spain", "mallorca": "Spain", "ibiza": "Spain", "barcelona": "Spain",
		"greece": "Greece", "crete": "Greece", "santorini": "Greece", "rhodes": "Greece",
		"turkey": "Turkey", "antalya": "Turkey", "bodrum": "Turkey",
		"italy": "Italy", "sardinia": "Italy", "sicily": "Italy", "rome": "Italy",
		"portugal": "Portugal", "algarve": "Portugal", "lisbon": "Portugal",
		"croatia": "Croatia", "dubrovnik": "Croatia",
		"egypt": "Egypt", "hurghada": "Egypt", "sharm": "Egypt",
		"thailand": "Thailand", "phuket": "Thailand", "bali": "Indonesia",
		"maldives": "Maldives", "caribbean": "Caribbean", "mexico": "Mexico",
		"canary": "Spain", "tenerife": "Spain", "fuerteventura": "Spain",
	}
	for keyword, dest := range destinations {
		if strings.Contains(q, keyword) {
			intent.Destination = dest
			break
		}
	}

	// Budget extraction
	budgets := []struct {
		keyword string
		amount  float64
	}{
		{"under 500", 500}, {"under 750", 750}, {"under 1000", 1000},
		{"under 1500", 1500}, {"under 2000", 2000}, {"under 2500", 2500},
		{"under 3000", 3000}, {"budget", 800}, {"cheap", 600}, {"luxury", 5000},
		{"affordable", 1000},
	}
	for _, b := range budgets {
		if strings.Contains(q, b.keyword) {
			intent.Budget = b.amount
			break
		}
	}

	// Month extraction
	months := []string{
		"january", "february", "march", "april", "may", "june",
		"july", "august", "september", "october", "november", "december",
	}
	for _, month := range months {
		if strings.Contains(q, month) {
			intent.Month = month
			break
		}
	}

	// Departure city
	cities := map[string]string{
		"stuttgart": "Stuttgart", "munich": "Munich", "frankfurt": "Frankfurt",
		"berlin": "Berlin", "hamburg": "Hamburg", "dusseldorf": "Dusseldorf",
		"cologne": "Cologne", "hanover": "Hanover", "nuremberg": "Nuremberg",
	}
	for keyword, city := range cities {
		if strings.Contains(q, keyword) {
			intent.DepartureCity = city
			break
		}
	}

	// Traveler type
	if strings.Contains(q, "family") || strings.Contains(q, "families") || strings.Contains(q, "kids") || strings.Contains(q, "children") {
		intent.TravelerType = "family"
		intent.Preferences = append(intent.Preferences, "family-friendly", "kids club")
	}
	if strings.Contains(q, "couple") || strings.Contains(q, "romantic") || strings.Contains(q, "honeymoon") {
		intent.TravelerType = "couple"
		intent.Preferences = append(intent.Preferences, "romantic", "adults-only")
	}
	if strings.Contains(q, "adventure") || strings.Contains(q, "active") || strings.Contains(q, "hiking") {
		intent.TravelerType = "adventure"
		intent.Preferences = append(intent.Preferences, "adventure", "outdoor activities")
	}

	// Direct flight
	if strings.Contains(q, "direct") || strings.Contains(q, "nonstop") || strings.Contains(q, "non-stop") {
		intent.DirectFlight = true
	}

	// Beach preference
	if strings.Contains(q, "beach") || strings.Contains(q, "sea") || strings.Contains(q, "ocean") || strings.Contains(q, "warm") {
		intent.Preferences = append(intent.Preferences, "beach")
	}

	// All-inclusive
	if strings.Contains(q, "all-inclusive") || strings.Contains(q, "all inclusive") {
		intent.Preferences = append(intent.Preferences, "all-inclusive")
	}

	return intent, nil
}

func (m *MockProvider) GenerateExplanations(_ context.Context, query string, intent *models.Intent, packages []models.Package) ([]string, error) {
	explanations := make([]string, len(packages))

	for i, pkg := range packages {
		var reasons []string

		if intent.Budget > 0 && pkg.PriceEUR <= intent.Budget {
			reasons = append(reasons, fmt.Sprintf("fits your budget at EUR %.0f (under EUR %.0f)", pkg.PriceEUR, intent.Budget))
		}

		if intent.Destination != "" && (strings.EqualFold(pkg.Country, intent.Destination) || strings.EqualFold(pkg.Destination, intent.Destination)) {
			reasons = append(reasons, fmt.Sprintf("located in %s as requested", pkg.Destination))
		}

		if intent.DirectFlight && pkg.FlightDirect {
			reasons = append(reasons, "offers a direct flight")
		}

		if intent.DepartureCity != "" && strings.EqualFold(pkg.DepartureCity, intent.DepartureCity) {
			reasons = append(reasons, fmt.Sprintf("departs from %s", pkg.DepartureCity))
		}

		if intent.TravelerType == "family" {
			for _, tag := range pkg.Tags {
				if strings.Contains(strings.ToLower(tag), "family") {
					reasons = append(reasons, "family-friendly resort with kids activities")
					break
				}
			}
		}

		if pkg.MealPlan == "all-inclusive" {
			reasons = append(reasons, "all-inclusive meal plan for hassle-free dining")
		}

		if pkg.HotelStars >= 4 {
			reasons = append(reasons, fmt.Sprintf("%d-star hotel with excellent ratings", pkg.HotelStars))
		}

		if len(reasons) == 0 {
			reasons = append(reasons, fmt.Sprintf("great %d-day trip to %s with %s at the %s",
				pkg.DurationDays, pkg.Destination, pkg.MealPlan, pkg.HotelName))
		}

		explanations[i] = fmt.Sprintf("This package is a strong match because it %s.", strings.Join(reasons, ", "))
	}

	return explanations, nil
}
