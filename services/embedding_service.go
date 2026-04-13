package services

import (
	"fmt"
	"math"

	"github.com/knights-analytics/hugot"
	"github.com/knights-analytics/hugot/pipelines"
)

// EmbeddingService generates vector embeddings for text using a local ONNX model.
type EmbeddingService struct {
	pipeline *pipelines.FeatureExtractionPipeline
	closeFn  func() error
}

// NewEmbeddingService creates an EmbeddingService backed by the ONNX model at modelPath.
// modelPath must point to a directory containing model.onnx, tokenizer.json, and config.json.
func NewEmbeddingService(modelPath string) (*EmbeddingService, error) {
	session, err := hugot.NewGoSession()
	if err != nil {
		return nil, fmt.Errorf("failed to create hugot session: %w", err)
	}

	pipeline, err := hugot.NewPipeline(session, hugot.FeatureExtractionConfig{
		ModelPath: modelPath,
		Name:      "document-embedder",
	})
	if err != nil {
		session.Destroy()
		return nil, fmt.Errorf("failed to create embedding pipeline: %w", err)
	}

	return &EmbeddingService{
		pipeline: pipeline,
		closeFn:  session.Destroy,
	}, nil
}

// Close releases resources held by the embedding session.
func (s *EmbeddingService) Close() {
	if err := s.closeFn(); err != nil {
		fmt.Printf("warning: failed to destroy embedding session: %v\n", err)
	}
}

// GenerateEmbedding generates a unit-normalized L2 embedding for the given text.
// Normalization ensures sqlite-vec distances stay in [0, 2], making cosine
// similarity = 1 - distance/2 and relevance percentages meaningful.
func (s *EmbeddingService) GenerateEmbedding(text string) ([]float32, error) {
	result, err := s.pipeline.RunPipeline([]string{text})
	if err != nil {
		return nil, fmt.Errorf("embedding pipeline failed: %w", err)
	}
	if len(result.Embeddings) == 0 {
		return nil, fmt.Errorf("pipeline returned no embeddings")
	}
	return normalizeL2(result.Embeddings[0]), nil
}

// normalizeL2 returns a unit-length copy of v. If v is the zero vector it is returned unchanged.
func normalizeL2(v []float32) []float32 {
	var sum float64
	for _, x := range v {
		sum += float64(x) * float64(x)
	}
	if sum == 0 {
		return v
	}
	norm := float32(math.Sqrt(sum))
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = x / norm
	}
	return out
}
