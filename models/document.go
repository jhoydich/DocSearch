package models

import "time"

// Document represents a Word document with its extracted text content.
type Document struct {
	ID        int64     `db:"id"`
	Filename  string    `db:"filename"`
	FilePath  string    `db:"file_path"`
	Content   string    `db:"content"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// Chunk is a word-count-bounded slice of a Document's text.
type Chunk struct {
	ID         int64  `db:"id"`
	DocumentID int64  `db:"document_id"`
	ChunkIndex int    `db:"chunk_index"`
	Content    string `db:"content"`
}

// ChunkResult is a single matching chunk returned by the KNN search.
type ChunkResult struct {
	ChunkID    int64   `db:"chunk_id"    json:"chunk_id"`
	ChunkIndex int     `db:"chunk_index" json:"chunk_index"`
	Content    string  `db:"content"     json:"content"`
	DocumentID int64   `db:"document_id" json:"document_id"`
	Filename   string  `db:"filename"    json:"filename"`
	FilePath   string  `db:"file_path"   json:"file_path"`
	Distance   float64 `db:"distance"    json:"distance"`
}

// DocumentSearchResult aggregates the best-matching chunks for one document.
// Score is the average cosine similarity (range 0–1) of the top chunks used.
type DocumentSearchResult struct {
	DocumentID int64         `json:"document_id"`
	Filename   string        `json:"filename"`
	FilePath   string        `json:"file_path"`
	Score      float64       `json:"score"`
	Chunks     []ChunkResult `json:"chunks"`
}
