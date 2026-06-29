package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
)

// MCP (Model Context Protocol) Server
//
// What is MCP?
// MCP is an open protocol that standardizes how LLM applications discover and
// call external tools. Instead of each AI client implementing custom integrations,
// MCP provides a universal interface: the client asks "what tools do you have?",
// the server responds with tool schemas, and the client can call them.
//
// Why use MCP here?
// By exposing TripGenie's search as an MCP tool, any MCP-compatible client
// (Claude Desktop, Cursor, custom agents) can search holiday packages without
// custom integration code. This decouples the search capability from any single UI.

const defaultAPIBase = "http://localhost:8080"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := getEnv("MCP_PORT", "9090")
	apiBase := getEnv("API_BASE_URL", defaultAPIBase)

	mux := http.NewServeMux()

	// MCP discovery endpoint
	mux.HandleFunc("/mcp/tools", func(w http.ResponseWriter, r *http.Request) {
		tools := map[string]interface{}{
			"tools": []map[string]interface{}{
				{
					"name":        "search_packages",
					"description": "Search for holiday packages using natural language. Returns ranked packages with AI-generated explanations of why each matches.",
					"inputSchema": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"query": map[string]interface{}{
								"type":        "string",
								"description": "Natural language trip description, e.g. 'warm beach in October, under 1500 EUR, direct flight from Stuttgart, good for families'",
							},
						},
						"required": []string{"query"},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(tools)
	})

	// MCP tool execution endpoint
	mux.HandleFunc("/mcp/execute", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Tool  string                 `json:"tool"`
			Input map[string]interface{} `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request")
			return
		}

		if req.Tool != "search_packages" {
			writeError(w, http.StatusNotFound, fmt.Sprintf("unknown tool: %s", req.Tool))
			return
		}

		query, ok := req.Input["query"].(string)
		if !ok || query == "" {
			writeError(w, http.StatusBadRequest, "query is required")
			return
		}

		// Forward to backend API
		searchBody, _ := json.Marshal(map[string]string{"query": query})
		resp, err := http.Post(apiBase+"/api/search", "application/json", bytes.NewReader(searchBody))
		if err != nil {
			logger.Error("backend request failed", "error", err)
			writeError(w, http.StatusBadGateway, "backend unavailable")
			return
		}
		defer resp.Body.Close()

		body, _ := io.ReadAll(resp.Body)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
	})

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok", "service": "mcp-server"})
	})

	logger.Info("MCP server starting", "port", port, "api_base", apiBase)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
