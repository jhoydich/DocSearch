package services

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"

	"DocumentSearch/models"
	"DocumentSearch/persistance"
)

// DocumentLoader reads .docx files from a directory and stores their chunks with embeddings.
type DocumentLoader struct {
	repo             *persistance.DocumentRepository
	embeddingService *EmbeddingService
	chunkSize        int // words per chunk
}

// NewDocumentLoader creates a DocumentLoader. chunkSize is the number of words per chunk.
func NewDocumentLoader(repo *persistance.DocumentRepository, embeddingService *EmbeddingService, chunkSize int) *DocumentLoader {
	return &DocumentLoader{repo: repo, embeddingService: embeddingService, chunkSize: chunkSize}
}

// LoadFolder loads all .docx files found directly in folderPath (non-recursive).
// Returns the count of successfully loaded documents.
func (l *DocumentLoader) LoadFolder(folderPath string) (int, error) {
	entries, err := os.ReadDir(folderPath)
	if err != nil {
		return 0, fmt.Errorf("failed to read directory %q: %w", folderPath, err)
	}

	count := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".docx") {
			continue
		}
		filePath := filepath.Join(folderPath, entry.Name())
		if err := l.loadDocument(filePath); err != nil {
			log.Printf("Warning: skipping %s: %v", entry.Name(), err)
			continue
		}
		count++
	}
	return count, nil
}

func (l *DocumentLoader) loadDocument(filePath string) error {
	content, err := extractDocxText(filePath)
	if err != nil {
		return fmt.Errorf("text extraction failed: %w", err)
	}
	if strings.TrimSpace(content) == "" {
		return fmt.Errorf("document contains no extractable text")
	}

	doc := &models.Document{
		Filename: filepath.Base(filePath),
		FilePath: filePath,
		Content:  content,
	}
	if err := l.repo.Upsert(doc); err != nil {
		return fmt.Errorf("database upsert failed: %w", err)
	}

	// Remove any previously stored chunks and embeddings for this document.
	if err := l.repo.DeleteChunksByDocument(doc.ID); err != nil {
		return fmt.Errorf("failed to clear old chunks: %w", err)
	}

	chunks := splitIntoChunks(content, l.chunkSize)
	for i, text := range chunks {
		chunk := &models.Chunk{
			DocumentID: doc.ID,
			ChunkIndex: i,
			Content:    text,
		}
		if err := l.repo.InsertChunk(chunk); err != nil {
			return fmt.Errorf("failed to insert chunk %d: %w", i, err)
		}

		embedding, err := l.embeddingService.GenerateEmbedding(text)
		if err != nil {
			return fmt.Errorf("embedding failed for chunk %d: %w", i, err)
		}

		if err := l.repo.InsertChunkEmbedding(chunk.ID, embedding); err != nil {
			return fmt.Errorf("failed to store embedding for chunk %d: %w", i, err)
		}
	}

	log.Printf("Loaded: %s — %d chunk(s) of ~%d words", doc.Filename, len(chunks), l.chunkSize)
	return nil
}

// splitIntoChunks divides text into slices of at most wordsPerChunk words.
func splitIntoChunks(text string, wordsPerChunk int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}
	var chunks []string
	for i := 0; i < len(words); i += wordsPerChunk {
		end := i + wordsPerChunk
		if end > len(words) {
			end = len(words)
		}
		chunks = append(chunks, strings.Join(words[i:end], " "))
	}
	return chunks
}

// extractDocxText extracts plain text from a .docx file.
// A .docx is a ZIP archive; the document body lives in word/document.xml.
func extractDocxText(filePath string) (string, error) {
	r, err := zip.OpenReader(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer r.Close()

	for _, f := range r.File {
		if f.Name == "word/document.xml" {
			rc, err := f.Open()
			if err != nil {
				return "", fmt.Errorf("failed to open document.xml: %w", err)
			}
			defer rc.Close()
			return parseDocumentXML(rc)
		}
	}
	return "", fmt.Errorf("word/document.xml not found in %s", filepath.Base(filePath))
}

// parseDocumentXML extracts all text runs from a WordprocessingML document XML stream.
// Text elements (<w:t>) are concatenated; a newline is emitted at each paragraph end (</w:p>).
func parseDocumentXML(r io.Reader) (string, error) {
	const wordNS = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"

	var builder strings.Builder
	decoder := xml.NewDecoder(r)
	tDepth := 0 // nesting depth inside <w:t> elements

	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("failed to parse XML: %w", err)
		}

		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Space == wordNS && t.Name.Local == "t" {
				tDepth++
			}
		case xml.CharData:
			if tDepth > 0 {
				builder.Write(t)
			}
		case xml.EndElement:
			if t.Name.Space == wordNS {
				switch t.Name.Local {
				case "t":
					tDepth--
				case "p":
					builder.WriteByte('\n')
				}
			}
		}
	}

	return strings.TrimSpace(builder.String()), nil
}
