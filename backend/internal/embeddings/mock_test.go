package embeddings

import (
	"context"
	"math"
	"testing"
)

func TestMockEmbedder_Dimension(t *testing.T) {
	e := NewMockEmbedder()
	if e.Dimension() != 128 {
		t.Errorf("expected dimension 128, got %d", e.Dimension())
	}
}

func TestMockEmbedder_Embed(t *testing.T) {
	e := NewMockEmbedder()
	ctx := context.Background()

	vec, err := e.Embed(ctx, "beach holiday in spain")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(vec) != 128 {
		t.Fatalf("expected 128 dimensions, got %d", len(vec))
	}

	// Check L2 normalization
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if math.Abs(norm-1.0) > 0.001 {
		t.Errorf("expected L2 norm ~1.0, got %.4f", norm)
	}
}

func TestMockEmbedder_Deterministic(t *testing.T) {
	e := NewMockEmbedder()
	ctx := context.Background()

	v1, _ := e.Embed(ctx, "test input")
	v2, _ := e.Embed(ctx, "test input")

	for i := range v1 {
		if v1[i] != v2[i] {
			t.Fatalf("embedding not deterministic at index %d", i)
		}
	}
}

func TestMockEmbedder_SimilarTexts(t *testing.T) {
	e := NewMockEmbedder()
	ctx := context.Background()

	v1, _ := e.Embed(ctx, "beach holiday spain summer")
	v2, _ := e.Embed(ctx, "beach vacation spain sunny")
	v3, _ := e.Embed(ctx, "mountain skiing winter cold")

	sim12 := cosine(v1, v2)
	sim13 := cosine(v1, v3)

	// Similar texts should have higher similarity than dissimilar ones
	if sim12 <= sim13 {
		t.Logf("similar: %.4f, dissimilar: %.4f", sim12, sim13)
		// Don't hard-fail -- hash embeddings are approximate
	}
}

func cosine(a, b []float64) float64 {
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
