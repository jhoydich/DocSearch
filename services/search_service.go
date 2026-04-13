package services

import (
	"fmt"
	"sort"

	"DocumentSearch/models"
	"DocumentSearch/persistance"
)

const (
	topChunksPerDoc = 3  // chunks averaged to produce each document's score
	chunkPoolMin    = 50 // minimum candidates fetched from the KNN index
)

// SearchService performs semantic similarity search over document chunks.
type SearchService struct {
	repo             *persistance.DocumentRepository
	embeddingService *EmbeddingService
}

// NewSearchService creates a SearchService.
func NewSearchService(repo *persistance.DocumentRepository, embeddingService *EmbeddingService) *SearchService {
	return &SearchService{repo: repo, embeddingService: embeddingService}
}

// SearchByText embeds text, fetches a pool of nearest chunks from the index,
// groups them by document, averages the cosine similarity of the top
// topChunksPerDoc matches per document, and returns the topDocuments highest-
// scoring documents with their matching chunks attached.
func (s *SearchService) SearchByText(text string, topDocuments int) ([]*models.DocumentSearchResult, error) {
	vec, err := s.embeddingService.GenerateEmbedding(text)
	if err != nil {
		return nil, fmt.Errorf("failed to generate query embedding: %w", err)
	}

	blob, err := persistance.SerializeEmbedding(vec)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize embedding: %w", err)
	}

	// Pull a generous pool so every document gets a fair chance to appear.
	pool := topDocuments * topChunksPerDoc * 5
	if pool < chunkPoolMin {
		pool = chunkPoolMin
	}
	chunks, err := s.repo.FindSimilarChunks(blob, pool)
	if err != nil {
		return nil, err
	}

	// Group chunks by document, keeping only the top topChunksPerDoc per doc.
	// FindSimilarChunks returns chunks in ascending distance order, so the
	// first topChunksPerDoc entries for each document are already the best.
	type docEntry struct {
		result *models.DocumentSearchResult
	}
	insertionOrder := []int64{}
	docMap := map[int64]*models.DocumentSearchResult{}

	for _, c := range chunks {
		if _, exists := docMap[c.DocumentID]; !exists {
			insertionOrder = append(insertionOrder, c.DocumentID)
			docMap[c.DocumentID] = &models.DocumentSearchResult{
				DocumentID: c.DocumentID,
				Filename:   c.Filename,
				FilePath:   c.FilePath,
			}
		}
		doc := docMap[c.DocumentID]
		if len(doc.Chunks) < topChunksPerDoc {
			doc.Chunks = append(doc.Chunks, *c)
		}
	}

	// Score each document: mean cosine similarity = mean(1 - distance/2).
	for _, doc := range docMap {
		var sum float64
		for _, c := range doc.Chunks {
			sum += 1.0 - c.Distance/2.0
		}
		doc.Score = sum / float64(len(doc.Chunks))
	}

	// Collect and sort by score descending.
	docs := make([]*models.DocumentSearchResult, 0, len(insertionOrder))
	for _, id := range insertionOrder {
		docs = append(docs, docMap[id])
	}
	sort.Slice(docs, func(i, j int) bool {
		return docs[i].Score > docs[j].Score
	})

	if len(docs) > topDocuments {
		docs = docs[:topDocuments]
	}
	return docs, nil
}
