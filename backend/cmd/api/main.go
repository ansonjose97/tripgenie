package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/rs/cors"

	"github.com/ansonjose97/tripgenie/internal/config"
	"github.com/ansonjose97/tripgenie/internal/embeddings"
	"github.com/ansonjose97/tripgenie/internal/handlers"
	"github.com/ansonjose97/tripgenie/internal/llm"
	"github.com/ansonjose97/tripgenie/internal/middleware"
	"github.com/ansonjose97/tripgenie/internal/rag"
	"github.com/ansonjose97/tripgenie/internal/repositories"
	"github.com/ansonjose97/tripgenie/internal/services"
)

func main() {
	// Structured JSON logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := config.Load()

	// Database connection
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		logger.Error("failed to ping database", "error", err)
		os.Exit(1)
	}
	logger.Info("database connected")

	// Run migrations
	if err := runMigrations(db); err != nil {
		logger.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	// Initialize LLM provider
	var llmProvider llm.Provider
	switch cfg.LLMProvider {
	case "openai":
		if cfg.OpenAIKey == "" {
			logger.Error("OPENAI_API_KEY required when LLM_PROVIDER=openai")
			os.Exit(1)
		}
		llmProvider = llm.NewOpenAIProvider(cfg.OpenAIKey)
	case "ollama":
		llmProvider = llm.NewOllamaProvider(cfg.OllamaURL, cfg.OllamaModel)
	default:
		llmProvider = llm.NewMockProvider()
	}
	logger.Info("LLM provider initialized", "provider", llmProvider.Name())

	// Initialize RAG pipeline
	embedder := embeddings.NewMockEmbedder()
	pipeline := rag.NewPipeline(embedder)

	// Load packages and index them
	repo := repositories.NewPackageRepository(db)
	packages, err := repo.GetAll(context.Background())
	if err != nil {
		logger.Error("failed to load packages", "error", err)
		os.Exit(1)
	}

	if err := pipeline.IndexPackages(context.Background(), packages); err != nil {
		logger.Error("failed to index packages", "error", err)
		os.Exit(1)
	}
	logger.Info("RAG pipeline indexed", "packages", len(packages))

	// Initialize services and handlers
	searchService := services.NewSearchService(llmProvider, pipeline, logger)
	searchHandler := handlers.NewSearchHandler(searchService)
	healthHandler := handlers.NewHealthHandler(db)
	metricsHandler := handlers.NewMetricsHandler(handlers.GlobalMetrics)
	packageHandler := handlers.NewPackageHandler(repo)

	// Router
	mux := http.NewServeMux()
	mux.HandleFunc("/api/search", searchHandler.Handle)
	mux.HandleFunc("/api/packages", packageHandler.HandleList)
	mux.HandleFunc("/api/packages/", packageHandler.HandleGet)
	mux.HandleFunc("/health", healthHandler.Handle)
	mux.HandleFunc("/metrics", metricsHandler.Handle)

	// Middleware stack
	var handler http.Handler = mux
	handler = middleware.MetricsMiddleware(handler)
	handler = middleware.Logging(logger)(handler)
	handler = middleware.RequestID(handler)

	// CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{cfg.AllowedOrigins},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "X-Request-ID"},
		AllowCredentials: true,
	})
	handler = c.Handler(handler)

	// Server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
	}
	logger.Info("server stopped")
}

func runMigrations(db *sql.DB) error {
	migrations := []string{
		`CREATE TABLE IF NOT EXISTS packages (
			id SERIAL PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			destination VARCHAR(255) NOT NULL,
			country VARCHAR(100) NOT NULL,
			region VARCHAR(100) NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			price_eur DECIMAL(10,2) NOT NULL,
			duration_days INTEGER NOT NULL,
			departure_city VARCHAR(100) NOT NULL,
			hotel_name VARCHAR(255) NOT NULL DEFAULT '',
			hotel_stars INTEGER NOT NULL DEFAULT 3,
			meal_plan VARCHAR(50) NOT NULL DEFAULT 'half-board',
			activities JSONB NOT NULL DEFAULT '[]',
			tags JSONB NOT NULL DEFAULT '[]',
			flight_direct BOOLEAN NOT NULL DEFAULT false,
			available_from DATE NOT NULL DEFAULT CURRENT_DATE,
			available_to DATE NOT NULL DEFAULT (CURRENT_DATE + INTERVAL '1 year'),
			image_url VARCHAR(500) NOT NULL DEFAULT '',
			created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_packages_country ON packages(country)`,
		`CREATE INDEX IF NOT EXISTS idx_packages_price ON packages(price_eur)`,
		`CREATE INDEX IF NOT EXISTS idx_packages_departure ON packages(departure_city)`,
		`CREATE INDEX IF NOT EXISTS idx_packages_destination ON packages(destination)`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	// Check if data already seeded
	var count int
	db.QueryRow("SELECT COUNT(*) FROM packages").Scan(&count)
	if count == 0 {
		slog.Info("seeding database with holiday packages...")
		seedData, err := os.ReadFile("migrations/002_seed_packages.sql")
		if err != nil {
			// Try from the binary's directory
			seedData, err = os.ReadFile("/app/migrations/002_seed_packages.sql")
			if err != nil {
				return fmt.Errorf("read seed file: %w", err)
			}
		}
		if _, err := db.Exec(string(seedData)); err != nil {
			return fmt.Errorf("seed data: %w", err)
		}
		slog.Info("database seeded successfully")
	} else {
		slog.Info("database already seeded", "count", count)
	}

	return nil
}
