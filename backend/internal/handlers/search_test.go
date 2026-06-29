package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ansonjose97/tripgenie/internal/models"
)

type mockSearchService struct{}

func (m *mockSearchService) Search(_ interface{}, query string) (*models.SearchResponse, error) {
	return &models.SearchResponse{
		Query: query,
		Intent: models.Intent{
			Destination: "Spain",
			Budget:      1500,
		},
		Results: []models.SearchResult{
			{
				Package: models.Package{
					ID: 1, Name: "Test Package", Destination: "Mallorca",
					Country: "Spain", PriceEUR: 799,
				},
				Score:       0.85,
				Explanation: "Great match",
			},
		},
	}, nil
}

func TestSearchHandler_MethodNotAllowed(t *testing.T) {
	handler := NewSearchHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/search", nil)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", w.Code)
	}
}

func TestSearchHandler_EmptyQuery(t *testing.T) {
	handler := NewSearchHandler(nil)
	body := bytes.NewBufferString(`{"query":""}`)
	req := httptest.NewRequest(http.MethodPost, "/api/search", body)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestSearchHandler_InvalidBody(t *testing.T) {
	handler := NewSearchHandler(nil)
	body := bytes.NewBufferString(`invalid json`)
	req := httptest.NewRequest(http.MethodPost, "/api/search", body)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	writeJSON(w, http.StatusOK, map[string]string{"hello": "world"})

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("expected application/json content type")
	}

	var result map[string]string
	json.NewDecoder(w.Body).Decode(&result)
	if result["hello"] != "world" {
		t.Errorf("expected 'world', got %q", result["hello"])
	}
}
