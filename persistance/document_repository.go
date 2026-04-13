package persistance

import (
	"fmt"
	"time"

	"DocumentSearch/models"

	"github.com/jmoiron/sqlx"
)

// DocumentRepository handles database operations for documents and their chunks.
type DocumentRepository struct {
	dbx *sqlx.DB
}

// NewDocumentRepository creates a new DocumentRepository.
func NewDocumentRepository(dbx *sqlx.DB) *DocumentRepository {
	return &DocumentRepository{dbx: dbx}
}

// Upsert inserts or updates a document by filename, setting doc.ID on success.
func (r *DocumentRepository) Upsert(doc *models.Document) error {
	query, err := GetQuery("documents", "upsert")
	if err != nil {
		return err
	}

	now := time.Now()
	if doc.CreatedAt.IsZero() {
		doc.CreatedAt = now
	}
	doc.UpdatedAt = now

	if _, err := r.dbx.NamedExec(query, doc); err != nil {
		return fmt.Errorf("failed to upsert document %s: %w", doc.Filename, err)
	}

	// Fetch the ID regardless of whether INSERT or UPDATE path was taken.
	if err := r.dbx.Get(&doc.ID, "SELECT id FROM documents WHERE filename = ?", doc.Filename); err != nil {
		return fmt.Errorf("failed to get document ID after upsert: %w", err)
	}
	return nil
}

// Count returns the total number of documents in the database.
func (r *DocumentRepository) Count() (int, error) {
	query, err := GetQuery("documents", "count")
	if err != nil {
		return 0, err
	}
	var count int
	if err := r.dbx.Get(&count, query); err != nil {
		return 0, fmt.Errorf("failed to count documents: %w", err)
	}
	return count, nil
}

// CountChunks returns the total number of chunks in the database.
func (r *DocumentRepository) CountChunks() (int, error) {
	var count int
	if err := r.dbx.Get(&count, "SELECT COUNT(*) FROM chunks"); err != nil {
		return 0, fmt.Errorf("failed to count chunks: %w", err)
	}
	return count, nil
}

// DeleteChunksByDocument removes all chunks (and their embeddings) for the given document ID.
func (r *DocumentRepository) DeleteChunksByDocument(documentID int64) error {
	return WithTransaction(r.dbx, func(tx *sqlx.Tx) error {
		// Delete embeddings first (vec0 has no FK support).
		if _, err := tx.Exec(`
			DELETE FROM vec_chunks WHERE chunk_id IN (
				SELECT id FROM chunks WHERE document_id = ?
			)`, documentID); err != nil {
			return fmt.Errorf("failed to delete chunk embeddings for document %d: %w", documentID, err)
		}
		if _, err := tx.Exec("DELETE FROM chunks WHERE document_id = ?", documentID); err != nil {
			return fmt.Errorf("failed to delete chunks for document %d: %w", documentID, err)
		}
		return nil
	})
}

// InsertChunk inserts a single chunk and sets chunk.ID to the new row's ID.
func (r *DocumentRepository) InsertChunk(chunk *models.Chunk) error {
	query, err := GetQuery("chunks", "insert")
	if err != nil {
		return err
	}
	result, err := r.dbx.NamedExec(query, chunk)
	if err != nil {
		return fmt.Errorf("failed to insert chunk %d for document %d: %w", chunk.ChunkIndex, chunk.DocumentID, err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get chunk insert ID: %w", err)
	}
	chunk.ID = id
	return nil
}

// InsertChunkEmbedding stores the embedding for a chunk in vec_chunks.
func (r *DocumentRepository) InsertChunkEmbedding(chunkID int64, embedding []float32) error {
	blob, err := SerializeEmbedding(embedding)
	if err != nil {
		return fmt.Errorf("failed to serialize embedding: %w", err)
	}
	query, err := GetQuery("vec_chunks", "insert")
	if err != nil {
		return err
	}
	type embDB struct {
		ChunkID   int64  `db:"chunk_id"`
		Embedding []byte `db:"embedding"`
	}
	if _, err := r.dbx.NamedExec(query, embDB{ChunkID: chunkID, Embedding: blob}); err != nil {
		return fmt.Errorf("failed to insert embedding for chunk %d: %w", chunkID, err)
	}
	return nil
}

// FindSimilarChunks runs a KNN search against vec_chunks, returning chunk content and parent doc info.
func (r *DocumentRepository) FindSimilarChunks(blob []byte, limit int) ([]*models.ChunkResult, error) {
	query, err := GetQuery("vec_chunks", "find_similar")
	if err != nil {
		return nil, err
	}
	var rows []models.ChunkResult
	if err := r.dbx.Select(&rows, query, blob, limit); err != nil {
		return nil, fmt.Errorf("KNN search failed: %w", err)
	}
	result := make([]*models.ChunkResult, len(rows))
	for i := range rows {
		result[i] = &rows[i]
	}
	return result, nil
}

// FlushAll deletes all documents, chunks, and embeddings from the database.
func (r *DocumentRepository) FlushAll() error {
	return WithTransaction(r.dbx, func(tx *sqlx.Tx) error {
		if _, err := tx.Exec("DELETE FROM vec_chunks"); err != nil {
			return fmt.Errorf("failed to flush vec_chunks: %w", err)
		}
		if _, err := tx.Exec("DELETE FROM chunks"); err != nil {
			return fmt.Errorf("failed to flush chunks: %w", err)
		}
		if _, err := tx.Exec("DELETE FROM documents"); err != nil {
			return fmt.Errorf("failed to flush documents: %w", err)
		}
		return nil
	})
}
