package embeddings

import (
	"context"
	"hash/fnv"
	"math"
	"strings"
)

const mockDimension = 128

// MockEmbedder generates deterministic embeddings using hash-based projection.
// No external API needed -- useful for local development and testing.
type MockEmbedder struct{}

func NewMockEmbedder() *MockEmbedder {
	return &MockEmbedder{}
}

func (m *MockEmbedder) Dimension() int {
	return mockDimension
}

func (m *MockEmbedder) Embed(_ context.Context, text string) ([]float64, error) {
	// Tokenize and generate a deterministic embedding via hashed projections.
	// This gives semantically similar texts somewhat similar vectors
	// because shared tokens hash to the same dimensions.
	words := tokenize(text)
	vec := make([]float64, mockDimension)

	for _, word := range words {
		h := fnv.New64a()
		h.Write([]byte(word))
		hash := h.Sum64()

		// Each word contributes to multiple dimensions
		for j := 0; j < 4; j++ {
			idx := int((hash + uint64(j)*2654435761) % uint64(mockDimension))
			sign := 1.0
			if (hash>>uint(j))&1 == 1 {
				sign = -1.0
			}
			vec[idx] += sign * 1.0
		}
	}

	// L2 normalize
	var norm float64
	for _, v := range vec {
		norm += v * v
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range vec {
			vec[i] /= norm
		}
	}

	return vec, nil
}

func tokenize(text string) []string {
	text = strings.ToLower(text)
	// Simple word tokenizer
	var words []string
	var current strings.Builder
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			current.WriteRune(r)
		} else {
			if current.Len() > 1 { // skip single-char tokens
				words = append(words, current.String())
			}
			current.Reset()
		}
	}
	if current.Len() > 1 {
		words = append(words, current.String())
	}
	return words
}
