package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ansonjose97/tripgenie/internal/models"
)

// OllamaProvider connects to a local Ollama instance using its OpenAI-compatible API.
type OllamaProvider struct {
	baseURL string
	model   string
	client  *http.Client
}

func NewOllamaProvider(baseURL, model string) *OllamaProvider {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if model == "" {
		model = "llama3.2"
	}
	return &OllamaProvider{
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		client:  &http.Client{Timeout: 120 * time.Second},
	}
}

func (o *OllamaProvider) Name() string {
	return "ollama"
}

func (o *OllamaProvider) ParseIntent(ctx context.Context, query string) (*models.Intent, error) {
	systemPrompt := `You are a travel intent parser. Extract structured travel preferences from the user's natural-language query.
Return a JSON object with ONLY these fields (omit fields not mentioned in the query):
{"destination":"string","budget":number,"currency":"EUR","month":"string","duration_days":number,"departure_city":"string","traveler_type":"string","preferences":["string"],"direct_flight":boolean}
CRITICAL RULES:
- Output ONLY the raw JSON object. Nothing else.
- NO comments, NO explanations, NO markdown, NO code fences.
- Do NOT include fields the user did not mention.
- Do NOT use null values. Simply omit unknown fields.`

	content, err := o.chat(ctx, systemPrompt, query)
	if err != nil {
		return nil, fmt.Errorf("ollama parse intent: %w", err)
	}

	// Strip markdown code fences if the model includes them
	content = stripCodeFences(content)

	// Parse into a flexible map first since small models return inconsistent types
	var raw map[string]interface{}
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		return nil, fmt.Errorf("parse intent response: %w (raw: %s)", err, content)
	}

	intent := &models.Intent{}
	if v, ok := raw["destination"].(string); ok && v != "unknown" && v != "" {
		intent.Destination = v
	}
	if v, ok := raw["budget"].(float64); ok {
		intent.Budget = v
	}
	if v, ok := raw["currency"].(string); ok && v != "" {
		intent.Currency = v
	}
	if v, ok := raw["month"].(string); ok && v != "unknown" && v != "" {
		intent.Month = v
	}
	if v, ok := raw["duration_days"].(float64); ok {
		intent.DurationDays = int(v)
	}
	if v, ok := raw["departure_city"].(string); ok && v != "unknown" && v != "" {
		intent.DepartureCity = v
	}
	if v, ok := raw["traveler_type"].(string); ok && v != "unknown" && v != "" {
		intent.TravelerType = v
	}
	if v, ok := raw["direct_flight"].(bool); ok {
		intent.DirectFlight = v
	}
	if prefs, ok := raw["preferences"].([]interface{}); ok {
		for _, p := range prefs {
			if s, ok := p.(string); ok {
				intent.Preferences = append(intent.Preferences, s)
			}
		}
	}
	return intent, nil
}

func (o *OllamaProvider) GenerateExplanations(ctx context.Context, query string, intent *models.Intent, packages []models.Package) ([]string, error) {
	systemPrompt := `You are a travel advisor. For each holiday package, write a 1-2 sentence explanation of why it matches the user's query. Be specific about price, destination, and amenities.
Return a JSON array of strings, one explanation per package in the same order. Return ONLY valid JSON, no markdown, no code fences.`

	var pkgSummaries []string
	for _, pkg := range packages {
		pkgSummaries = append(pkgSummaries, fmt.Sprintf(
			"Package %d: %s - %s, %s. EUR %.0f, %d days from %s. Hotel: %s (%d stars). Meal: %s. Tags: %s",
			pkg.ID, pkg.Name, pkg.Destination, pkg.Country, pkg.PriceEUR,
			pkg.DurationDays, pkg.DepartureCity, pkg.HotelName, pkg.HotelStars,
			pkg.MealPlan, strings.Join(pkg.Tags, ", "),
		))
	}

	userMsg := fmt.Sprintf("User query: %s\n\nIntent: %+v\n\nPackages:\n%s",
		query, intent, strings.Join(pkgSummaries, "\n"))

	content, err := o.chat(ctx, systemPrompt, userMsg)
	if err != nil {
		return nil, fmt.Errorf("ollama generate explanations: %w", err)
	}

	content = stripCodeFences(content)

	// Extract just the JSON array -- small models often append garbage after it
	content = extractJSONArray(content)

	var explanations []string
	if err := json.Unmarshal([]byte(content), &explanations); err != nil {
		// Fallback: generate generic explanations rather than failing
		explanations = make([]string, len(packages))
		for i, pkg := range packages {
			explanations[i] = fmt.Sprintf("%s in %s, %s -- %d days, EUR %.0f, %s.",
				pkg.Name, pkg.Destination, pkg.Country, pkg.DurationDays, pkg.PriceEUR, pkg.MealPlan)
		}
	}

	for len(explanations) < len(packages) {
		explanations = append(explanations, "A great travel option that matches your preferences.")
	}
	return explanations[:len(packages)], nil
}

func (o *OllamaProvider) chat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
	reqBody := chatRequest{
		Model: o.model,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userMessage},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	url := o.baseURL + "/v1/chat/completions"
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("ollama request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama API error %d: %s", resp.StatusCode, string(respBytes))
	}

	var chatResp chatResponse
	if err := json.Unmarshal(respBytes, &chatResp); err != nil {
		return "", fmt.Errorf("parse response: %w", err)
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return chatResp.Choices[0].Message.Content, nil
}

// extractJSONArray finds the first complete JSON array in a string.
func extractJSONArray(s string) string {
	start := strings.Index(s, "[")
	if start == -1 {
		return s
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s
}

// stripCodeFences removes markdown code fences that local models sometimes add.
func stripCodeFences(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```json") {
		s = strings.TrimPrefix(s, "```json")
	} else if strings.HasPrefix(s, "```") {
		s = strings.TrimPrefix(s, "```")
	}
	if strings.HasSuffix(s, "```") {
		s = strings.TrimSuffix(s, "```")
	}
	s = strings.TrimSpace(s)
	// Remove C-style block comments (/* ... */) that small models sometimes inject
	for {
		start := strings.Index(s, "/*")
		if start == -1 {
			break
		}
		end := strings.Index(s[start:], "*/")
		if end == -1 {
			break
		}
		s = s[:start] + s[start+end+2:]
	}
	// Remove // line comments
	lines := strings.Split(s, "\n")
	var cleaned []string
	for _, line := range lines {
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = line[:idx]
		}
		cleaned = append(cleaned, line)
	}
	s = strings.Join(cleaned, "\n")
	// Remove trailing commas before } or ] (common LLM mistake)
	s = strings.ReplaceAll(s, ",\n}", "\n}")
	s = strings.ReplaceAll(s, ",\n]", "\n]")
	s = strings.ReplaceAll(s, ", }", "}")
	s = strings.ReplaceAll(s, ", ]", "]")
	return strings.TrimSpace(s)
}
