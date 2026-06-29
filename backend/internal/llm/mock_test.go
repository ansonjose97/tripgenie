package llm

import (
	"context"
	"testing"

	"github.com/ansonjose97/tripgenie/internal/models"
)

func TestMockProvider_ParseIntent(t *testing.T) {
	provider := NewMockProvider()

	tests := []struct {
		name     string
		query    string
		wantDest string
		wantBudg float64
		wantType string
		wantDirect bool
	}{
		{
			name:     "beach family budget spain",
			query:    "warm beach in Spain, under 1500, good for families, direct flight",
			wantDest: "Spain",
			wantBudg: 1500,
			wantType: "family",
			wantDirect: true,
		},
		{
			name:     "romantic santorini",
			query:    "romantic honeymoon in santorini",
			wantDest: "Greece",
			wantType: "couple",
		},
		{
			name:     "budget turkey",
			query:    "cheap holiday in turkey from stuttgart",
			wantDest: "Turkey",
			wantBudg: 600,
		},
		{
			name:     "adventure hiking",
			query:    "adventure hiking trip in october",
			wantType: "adventure",
		},
		{
			name:     "empty query",
			query:    "I want a nice vacation",
			wantDest: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			intent, err := provider.ParseIntent(context.Background(), tt.query)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantDest != "" && intent.Destination != tt.wantDest {
				t.Errorf("destination: got %q, want %q", intent.Destination, tt.wantDest)
			}
			if tt.wantBudg > 0 && intent.Budget != tt.wantBudg {
				t.Errorf("budget: got %.0f, want %.0f", intent.Budget, tt.wantBudg)
			}
			if tt.wantType != "" && intent.TravelerType != tt.wantType {
				t.Errorf("traveler type: got %q, want %q", intent.TravelerType, tt.wantType)
			}
			if tt.wantDirect && !intent.DirectFlight {
				t.Error("expected direct flight")
			}
		})
	}
}

func TestMockProvider_GenerateExplanations(t *testing.T) {
	provider := NewMockProvider()
	intent := &models.Intent{
		Budget:       1500,
		Destination:  "Spain",
		TravelerType: "family",
		DirectFlight: true,
	}

	packages := []models.Package{
		{
			ID: 1, Name: "Mallorca Beach", Destination: "Mallorca", Country: "Spain",
			PriceEUR: 799, DurationDays: 7, DepartureCity: "Stuttgart",
			HotelName: "Hotel Playa", HotelStars: 4, MealPlan: "all-inclusive",
			FlightDirect: true, Tags: []string{"family", "beach"},
		},
		{
			ID: 2, Name: "Basic Trip", Destination: "Somewhere", Country: "Elsewhere",
			PriceEUR: 500, DurationDays: 5, DepartureCity: "Berlin",
			HotelName: "Hotel Basic", HotelStars: 3, MealPlan: "half-board",
		},
	}

	explanations, err := provider.GenerateExplanations(context.Background(), "family beach spain", intent, packages)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(explanations) != len(packages) {
		t.Fatalf("expected %d explanations, got %d", len(packages), len(explanations))
	}

	for i, exp := range explanations {
		if exp == "" {
			t.Errorf("explanation %d is empty", i)
		}
	}
}

func TestMockProvider_Name(t *testing.T) {
	p := NewMockProvider()
	if p.Name() != "mock" {
		t.Errorf("expected 'mock', got %q", p.Name())
	}
}
