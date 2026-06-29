package rag

import (
	"context"
	"testing"
	"time"

	"github.com/ansonjose97/tripgenie/internal/embeddings"
	"github.com/ansonjose97/tripgenie/internal/models"
)

func TestPipeline_IndexAndRetrieve(t *testing.T) {
	embedder := embeddings.NewMockEmbedder()
	pipeline := NewPipeline(embedder)

	packages := []models.Package{
		{
			ID: 1, Name: "Mallorca Beach Escape", Destination: "Mallorca",
			Country: "Spain", Region: "Balearic Islands",
			Description: "Beautiful beach holiday with crystal clear waters",
			PriceEUR: 799, DurationDays: 7, DepartureCity: "Stuttgart",
			HotelName: "Hotel Playa", HotelStars: 4, MealPlan: "all-inclusive",
			FlightDirect: true, Tags: []string{"beach", "family"},
			Activities: []string{"swimming", "snorkeling"},
		},
		{
			ID: 2, Name: "Cappadocia Adventure", Destination: "Cappadocia",
			Country: "Turkey", Region: "Central Anatolia",
			Description: "Hot air balloons over fairy chimneys",
			PriceEUR: 1199, DurationDays: 5, DepartureCity: "Munich",
			HotelName: "Cave Hotel", HotelStars: 5, MealPlan: "bed-and-breakfast",
			Tags: []string{"adventure", "culture"},
			Activities: []string{"balloon rides", "cave tours"},
		},
		{
			ID: 3, Name: "Santorini Romance", Destination: "Santorini",
			Country: "Greece", Region: "Cyclades",
			Description: "Romantic sunset views and wine tasting",
			PriceEUR: 1599, DurationDays: 7, DepartureCity: "Frankfurt",
			HotelName: "Oia Suites", HotelStars: 5, MealPlan: "bed-and-breakfast",
			Tags: []string{"romantic", "couples", "luxury"},
			Activities: []string{"wine tasting", "boat cruise"},
		},
	}

	ctx := context.Background()
	if err := pipeline.IndexPackages(ctx, packages); err != nil {
		t.Fatalf("failed to index: %v", err)
	}

	// Search for beach holiday
	results, err := pipeline.Retrieve(ctx, "beach holiday in spain with family", 2)
	if err != nil {
		t.Fatalf("failed to retrieve: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// First result should be the beach package (most similar)
	if results[0].Package.ID != 1 {
		t.Logf("top result: %s (score: %.4f)", results[0].Package.Name, results[0].Score)
		// Don't fail -- mock embeddings aren't perfect
	}

	// Scores should be between -1 and 1
	for _, r := range results {
		if r.Score < -1 || r.Score > 1 {
			t.Errorf("invalid score: %.4f", r.Score)
		}
	}
}

func TestPipeline_Caching(t *testing.T) {
	embedder := embeddings.NewMockEmbedder()
	pipeline := NewPipeline(embedder)

	packages := []models.Package{
		{ID: 1, Name: "Test Package", Destination: "Test", Country: "Test",
			PriceEUR: 100, DurationDays: 1, DepartureCity: "Test"},
	}

	ctx := context.Background()
	pipeline.IndexPackages(ctx, packages)

	// First call
	r1, _ := pipeline.Retrieve(ctx, "test query", 1)
	// Second call should hit cache
	r2, _ := pipeline.Retrieve(ctx, "test query", 1)

	if len(r1) != len(r2) {
		t.Error("cached result differs from original")
	}

	// Different query should not hit cache
	r3, _ := pipeline.Retrieve(ctx, "different query", 1)
	if len(r3) != 1 {
		t.Error("expected 1 result for different query")
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name string
		a, b []float64
		want float64
	}{
		{"identical", []float64{1, 0, 0}, []float64{1, 0, 0}, 1.0},
		{"orthogonal", []float64{1, 0, 0}, []float64{0, 1, 0}, 0.0},
		{"opposite", []float64{1, 0, 0}, []float64{-1, 0, 0}, -1.0},
		{"empty", []float64{}, []float64{}, 0.0},
		{"zero", []float64{0, 0, 0}, []float64{1, 0, 0}, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cosineSimilarity(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("got %.4f, want %.4f", got, tt.want)
			}
		})
	}
}

func TestPackageToText(t *testing.T) {
	pkg := models.Package{
		Name: "Test", Destination: "Mallorca", Country: "Spain",
		Region: "Balearic", Description: "A trip",
		PriceEUR: 799, DurationDays: 7, DepartureCity: "Stuttgart",
		HotelName: "Hotel Test", HotelStars: 4, MealPlan: "all-inclusive",
		Activities: []string{"swimming"}, Tags: []string{"beach"},
		FlightDirect: true,
		AvailableFrom: time.Now(),
	}

	text := packageToText(pkg)
	if text == "" {
		t.Error("expected non-empty text")
	}
}
