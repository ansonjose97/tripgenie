package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/ansonjose97/tripgenie/internal/llm"
	"github.com/ansonjose97/tripgenie/internal/models"
	"github.com/ansonjose97/tripgenie/internal/rag"
)

type SearchService interface {
	Search(ctx context.Context, query string) (*models.SearchResponse, error)
}

type searchService struct {
	llmProvider llm.Provider
	ragPipeline *rag.Pipeline
	logger      *slog.Logger
}

func NewSearchService(provider llm.Provider, pipeline *rag.Pipeline, logger *slog.Logger) SearchService {
	return &searchService{
		llmProvider: provider,
		ragPipeline: pipeline,
		logger:      logger,
	}
}

func (s *searchService) Search(ctx context.Context, query string) (*models.SearchResponse, error) {
	start := time.Now()

	// Step 1: Parse intent
	intent, err := s.llmProvider.ParseIntent(ctx, query)
	if err != nil {
		s.logger.Error("failed to parse intent", "error", err, "query", query)
		return nil, err
	}
	s.logger.Info("parsed intent", "intent", intent, "latency_ms", time.Since(start).Milliseconds())

	// Step 2: RAG retrieval
	ragStart := time.Now()
	scored, err := s.ragPipeline.Retrieve(ctx, query, 10)
	if err != nil {
		s.logger.Error("failed to retrieve packages", "error", err)
		return nil, err
	}
	s.logger.Info("RAG retrieval complete", "count", len(scored), "latency_ms", time.Since(ragStart).Milliseconds())

	// Extract packages for explanation
	packages := make([]models.Package, len(scored))
	for i, sp := range scored {
		packages[i] = sp.Package
	}

	// Step 3: Generate explanations
	explStart := time.Now()
	explanations, err := s.llmProvider.GenerateExplanations(ctx, query, intent, packages)
	if err != nil {
		s.logger.Error("failed to generate explanations", "error", err)
		return nil, err
	}
	s.logger.Info("explanations generated", "latency_ms", time.Since(explStart).Milliseconds())

	// Step 4: Build response
	results := make([]models.SearchResult, len(scored))
	for i, sp := range scored {
		explanation := ""
		if i < len(explanations) {
			explanation = explanations[i]
		}
		results[i] = models.SearchResult{
			Package:     sp.Package,
			Score:       sp.Score,
			Explanation: explanation,
		}
	}

	s.logger.Info("search complete", "total_latency_ms", time.Since(start).Milliseconds(), "results", len(results))

	return &models.SearchResponse{
		Query:   query,
		Intent:  *intent,
		Results: results,
	}, nil
}
