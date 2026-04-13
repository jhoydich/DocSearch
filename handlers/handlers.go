package handlers

import (
	"net/http"

	"DocumentSearch/persistance"
	"DocumentSearch/services"

	"github.com/labstack/echo/v4"
)

// Handler holds shared dependencies for all HTTP handlers.
type Handler struct {
	docRepo          *persistance.DocumentRepository
	embeddingService *services.EmbeddingService
	defaultChunkSize int
}

// New creates a Handler.
func New(docRepo *persistance.DocumentRepository, embeddingService *services.EmbeddingService, defaultChunkSize int) *Handler {
	return &Handler{
		docRepo:          docRepo,
		embeddingService: embeddingService,
		defaultChunkSize: defaultChunkSize,
	}
}

// Status handles GET /api/status
func (h *Handler) Status(c echo.Context) error {
	docCount, err := h.docRepo.Count()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, errResp(err.Error()))
	}
	chunkCount, err := h.docRepo.CountChunks()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, errResp(err.Error()))
	}
	return c.JSON(http.StatusOK, map[string]any{
		"document_count": docCount,
		"chunk_count":    chunkCount,
	})
}

// Search handles POST /api/search
// Body: {"query": "...", "limit": 10}
func (h *Handler) Search(c echo.Context) error {
	var req struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errResp("invalid request body"))
	}
	if req.Query == "" {
		return c.JSON(http.StatusBadRequest, errResp("query is required"))
	}
	if req.Limit <= 0 {
		req.Limit = 3
	}

	svc := services.NewSearchService(h.docRepo, h.embeddingService)
	results, err := svc.SearchByText(req.Query, req.Limit)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, errResp(err.Error()))
	}
	return c.JSON(http.StatusOK, map[string]any{"results": results})
}

// Load handles POST /api/load
// Body: {"folder": "...", "chunk_size": 200}
// Synchronously loads all .docx files from the given folder.
func (h *Handler) Load(c echo.Context) error {
	var req struct {
		Folder    string `json:"folder"`
		ChunkSize int    `json:"chunk_size"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errResp("invalid request body"))
	}
	if req.Folder == "" {
		return c.JSON(http.StatusBadRequest, errResp("folder is required"))
	}
	if req.ChunkSize <= 0 {
		req.ChunkSize = h.defaultChunkSize
	}

	loader := services.NewDocumentLoader(h.docRepo, h.embeddingService, req.ChunkSize)
	loaded, err := loader.LoadFolder(req.Folder)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, errResp(err.Error()))
	}

	total, _ := h.docRepo.Count()
	return c.JSON(http.StatusOK, map[string]any{
		"documents_loaded": loaded,
		"total_documents":  total,
	})
}

func errResp(msg string) map[string]string {
	return map[string]string{"error": msg}
}
