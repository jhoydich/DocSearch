package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"DocumentSearch/handlers"
	"DocumentSearch/persistance"
	"DocumentSearch/services"

	"github.com/knights-analytics/hugot"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Model download flags (stand-alone operation, exits after download)
	downloadModel := flag.String("download-model", "", "HuggingFace model ID to download, e.g. KnightsAnalytics/all-MiniLM-L6-v2")
	modelsDir := flag.String("models-dir", "./models", "directory where downloaded models are stored")

	// Shared flags
	dbPath := flag.String("db", "data/documents.db", "path to SQLite database file")
	modelPath := flag.String("model", "", "path to local ONNX embedding model directory (required unless -download-model is used)")
	chunkSize := flag.Int("chunk-size", 200, "number of words per chunk when loading documents")

	// Server mode flags
	serve := flag.Bool("serve", false, "start the web server")
	host := flag.String("host", "localhost", "server host")
	port := flag.Int("port", 8080, "server port")
	staticDir := flag.String("static", "frontend/dist", "path to built frontend directory")

	// CLI mode flags
	docsFolder := flag.String("docs", "", "folder containing .docx files to load")
	searchQuery := flag.String("search", "", "text query for semantic search")
	limit := flag.Int("limit", 5, "maximum number of CLI search results (top documents)")
	reload := flag.Bool("reload", false, "flush all documents and embeddings before loading")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  Download model: DocumentSearch -download-model <hf-model-id> [-models-dir <dir>]\n")
		fmt.Fprintf(os.Stderr, "  Server:         DocumentSearch -model <path> -serve [-host <host>] [-port <port>]\n")
		fmt.Fprintf(os.Stderr, "  CLI:            DocumentSearch -model <path> [-docs <folder>] [-search <query>]\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	// ── Download mode ─────────────────────────────────────────────────────────
	if *downloadModel != "" {
		runDownload(*downloadModel, *modelsDir)
		return
	}

	// ── Normal mode: require -model ───────────────────────────────────────────
	if !*serve && *docsFolder == "" && *searchQuery == "" {
		flag.Usage()
		os.Exit(1)
	}
	if *modelPath == "" {
		log.Fatal("-model flag is required (or use -download-model to fetch one first)")
	}

	// Open database and run migrations
	persistor, err := persistance.New(*dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer persistor.Close()

	if err := persistor.RunMigrations(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	log.Printf("Database ready: %s", *dbPath)

	// Initialise embedding service
	embeddingService, err := services.NewEmbeddingService(*modelPath)
	if err != nil {
		log.Fatalf("Failed to initialise embedding service: %v", err)
	}
	defer embeddingService.Close()
	log.Printf("Embedding service ready: %s", *modelPath)

	docRepo := persistance.NewDocumentRepository(persistor.DBX())

	// ── Server mode ───────────────────────────────────────────────────────────
	if *serve {
		h := handlers.New(docRepo, embeddingService, *chunkSize)

		e := echo.New()
		e.HideBanner = true
		e.Use(middleware.Logger())
		e.Use(middleware.Recover())
		e.Use(middleware.CORS())

		e.GET("/api/status", h.Status)
		e.POST("/api/search", h.Search)
		e.POST("/api/load", h.Load)

		if info, err := os.Stat(*staticDir); err == nil && info.IsDir() {
			e.Static("/assets", filepath.Join(*staticDir, "assets"))
			e.GET("/*", func(c echo.Context) error {
				return c.File(filepath.Join(*staticDir, "index.html"))
			})
			log.Printf("Serving frontend from %s", *staticDir)
		}

		addr := fmt.Sprintf("%s:%d", *host, *port)
		go func() {
			log.Printf("Server listening on http://%s", addr)
			if err := e.Start(addr); err != nil {
				log.Printf("Server stopped: %v", err)
			}
		}()

		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Println("Shutting down...")
		return
	}

	// ── CLI mode ──────────────────────────────────────────────────────────────
	if *reload {
		if *docsFolder == "" {
			log.Fatal("-docs flag is required when using -reload")
		}
		log.Println("Flushing all documents and embeddings...")
		if err := docRepo.FlushAll(); err != nil {
			log.Fatalf("Failed to flush database: %v", err)
		}
	}

	if *docsFolder != "" {
		loader := services.NewDocumentLoader(docRepo, embeddingService, *chunkSize)
		log.Printf("Loading .docx files from %s (chunk size: %d words)...", *docsFolder, *chunkSize)
		count, err := loader.LoadFolder(*docsFolder)
		if err != nil {
			log.Fatalf("Failed to load documents: %v", err)
		}
		log.Printf("Done — %d document(s) loaded", count)
	}

	if *searchQuery != "" {
		svc := services.NewSearchService(docRepo, embeddingService)
		results, err := svc.SearchByText(*searchQuery, *limit)
		if err != nil {
			log.Fatalf("Search failed: %v", err)
		}
		if len(results) == 0 {
			fmt.Println("No results found.")
			return
		}
		fmt.Printf("Top %d document(s) for: %q\n\n", len(results), *searchQuery)
		for i, doc := range results {
			fmt.Printf("%d. %s  (score: %.0f%%)\n", i+1, doc.Filename, doc.Score*100)
			for _, c := range doc.Chunks {
				snippet := strings.ReplaceAll(c.Content, "\n", " ")
				if len(snippet) > 200 {
					snippet = snippet[:200] + "..."
				}
				fmt.Printf("   [chunk %d | %.0f%%] %s\n", c.ChunkIndex+1, (1-c.Distance/2)*100, snippet)
			}
			fmt.Println()
		}
	}
}

// runDownload fetches modelID from HuggingFace into modelsDir and prints the
// resulting local path, which can then be passed to -model.
func runDownload(modelID, modelsDir string) {
	opts := hugot.NewDownloadOptions()
	opts.Verbose = true

	log.Printf("Downloading %s into %s ...", modelID, modelsDir)

	localPath, err := hugot.DownloadModel(modelID, modelsDir, opts)
	if err != nil {
		log.Fatalf("Download failed: %v", err)
	}

	fmt.Printf("\nModel downloaded to: %s\n", localPath)
	fmt.Printf("Start the server with:\n  -model %s\n", localPath)
}
