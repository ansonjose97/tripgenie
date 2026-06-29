package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/ansonjose97/tripgenie/internal/models"
)

type OpenAIProvider struct {
	apiKey string
	model  string
	client *http.Client
}

func NewOpenAIProvider(apiKey string) *OpenAIProvider {
	return &OpenAIProvider{
		apiKey: apiKey,
		model:  "gpt-4o-mini",
		client: &http.Client{},
	}
}

func (o *OpenAIProvider) Name() string {
	return "openai"
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model    string        `json:"model"`
	Messages []chatMessage `json:"messages"`
}

type chatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (o *OpenAIProvider) ParseIntent(ctx context.Context, query string) (*models.Intent, error) {
	systemPrompt := `You are a travel intent parser. Extract structured travel preferences from the user's natural-language query.
Return a JSON object with these fields (omit fields that aren't mentioned):
- destination: string (country or region)
- budget: number (max budget in EUR)
- currency: string (default "EUR")
- month: string (travel month)
- duration_days: number
- departure_city: string
- traveler_type: string (family, couple, solo, adventure, group)
- preferences: string[] (e.g., "beach", "all-inclusive", "romantic")
- direct_flight: boolean
Return ONLY valid JSON, no markdown.`

	content, err := o.chat(ctx, systemPrompt, query)
	if err != nil {
		return nil, fmt.Errorf("openai parse intent: %w", err)
	}

	var intent models.Intent
	if err := json.Unmarshal([]byte(content), &intent); err != nil {
		return nil, fmt.Errorf("parse intent response: %w", err)
	}
	return &intent, nil
}

func (o *OpenAIProvider) GenerateExplanations(ctx context.Context, query string, intent *models.Intent, packages []models.Package) ([]string, error) {
	systemPrompt := `You are a travel advisor. For each holiday package, write a 1-2 sentence explanation of why it matches the user's query. Be specific about price, destination, and amenities.
Return a JSON array of strings, one explanation per package in the same order. Return ONLY valid JSON, no markdown.`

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
		return nil, fmt.Errorf("openai generate explanations: %w", err)
	}

	var explanations []string
	if err := json.Unmarshal([]byte(content), &explanations); err != nil {
		return nil, fmt.Errorf("parse explanations response: %w", err)
	}

	// Pad/truncate to match package count
	for len(explanations) < len(packages) {
		explanations = append(explanations, "A great travel option that matches your preferences.")
	}
	return explanations[:len(packages)], nil
}

func (o *OpenAIProvider) chat(ctx context.Context, systemPrompt, userMessage string) (string, error) {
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

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/chat/completions", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.apiKey)

	resp, err := o.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("openai API error %d: %s", resp.StatusCode, string(respBytes))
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
