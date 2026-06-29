package llm

import (
	"context"

	"github.com/ansonjose97/tripgenie/internal/models"
)

// Provider defines the interface for LLM integrations.
// Implementations can be swapped via the LLM_PROVIDER env var.
type Provider interface {
	// ParseIntent extracts structured travel intent from a natural-language query.
	ParseIntent(ctx context.Context, query string) (*models.Intent, error)

	// GenerateExplanations produces natural-language explanations for why each
	// package matches the user's query.
	GenerateExplanations(ctx context.Context, query string, intent *models.Intent, packages []models.Package) ([]string, error)

	// Name returns the provider identifier (e.g., "mock", "openai").
	Name() string
}
