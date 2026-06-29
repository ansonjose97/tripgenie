package rag

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ansonjose97/tripgenie/internal/models"
)

// EmbeddingProvider generates vector embeddings from text.
type EmbeddingProvider interface {
	Embed(ctx context.Context, text string) ([]float64, error)
	Dimension() int
}

// Pipeline performs RAG: embed query, retrieve similar packages, return ranked results.
type Pipeline struct {
	embedder   EmbeddingProvider
	packages   []models.Package
	embeddings [][]float64
	cache      sync.Map
	cacheTTL   time.Duration
	mu         sync.RWMutex
}

type cacheEntry struct {
	results   []ScoredPackage
	expiresAt time.Time
}

type ScoredPackage struct {
	Package models.Package
	Score   float64
}

func NewPipeline(embedder EmbeddingProvider) *Pipeline {
	return &Pipeline{
		embedder: embedder,
		cacheTTL: 5 * time.Minute,
	}
}

// IndexPackages embeds all packages and stores them for retrieval.
func (p *Pipeline) IndexPackages(ctx context.Context, packages []models.Package) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.packages = packages
	p.embeddings = make([][]float64, len(packages))

	for i, pkg := range packages {
		text := packageToText(pkg)
		embedding, err := p.embedder.Embed(ctx, text)
		if err != nil {
			return fmt.Errorf("embed package %d: %w", pkg.ID, err)
		}
		p.embeddings[i] = embedding
	}

	return nil
}

// Retrieve finds the top-k most similar packages to the query.
func (p *Pipeline) Retrieve(ctx context.Context, query string, topK int) ([]ScoredPackage, error) {
	// Check cache
	cacheKey := cacheHash(query)
	if cached, ok := p.cache.Load(cacheKey); ok {
		entry := cached.(*cacheEntry)
		if time.Now().Before(entry.expiresAt) {
			return entry.results, nil
		}
		p.cache.Delete(cacheKey)
	}

	// Embed query
	queryEmbedding, err := p.embedder.Embed(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	// Compute similarities
	scored := make([]ScoredPackage, len(p.packages))
	for i, pkgEmbed := range p.embeddings {
		score := cosineSimilarity(queryEmbedding, pkgEmbed)
		scored[i] = ScoredPackage{
			Package: p.packages[i],
			Score:   score,
		}
	}

	// Sort by score descending
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	// Take top-k
	if topK > len(scored) {
		topK = len(scored)
	}
	results := scored[:topK]

	// Cache results
	p.cache.Store(cacheKey, &cacheEntry{
		results:   results,
		expiresAt: time.Now().Add(p.cacheTTL),
	})

	return results, nil
}

func packageToText(pkg models.Package) string {
	parts := []string{
		pkg.Name,
		pkg.Destination,
		pkg.Country,
		pkg.Region,
		pkg.Description,
		fmt.Sprintf("EUR %.0f", pkg.PriceEUR),
		fmt.Sprintf("%d days", pkg.DurationDays),
		fmt.Sprintf("from %s", pkg.DepartureCity),
		pkg.HotelName,
		fmt.Sprintf("%d star hotel", pkg.HotelStars),
		pkg.MealPlan,
	}
	parts = append(parts, pkg.Activities...)
	parts = append(parts, pkg.Tags...)
	if pkg.FlightDirect {
		parts = append(parts, "direct flight")
	}
	return strings.Join(parts, " ")
}

func cosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

func cacheHash(query string) string {
	normalized := strings.ToLower(strings.TrimSpace(query))
	h := sha256.Sum256([]byte(normalized))
	return fmt.Sprintf("%x", h)
}
