package persistance

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"

	sqlite_vec "github.com/asg017/sqlite-vec-go-bindings/cgo"
	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"github.com/pressly/goose/v3"
)

//go:embed migrations
var migrationsFS embed.FS

func init() {
	sqlite_vec.Auto()
}

// Persistor manages the database connection.
type Persistor struct {
	db  *sql.DB
	dbx *sqlx.DB
}

// New opens the SQLite database at dbPath, creating parent directories as needed.
func New(dbPath string) (*Persistor, error) {
	dbDir := filepath.Dir(dbPath)
	if dbDir != "" && dbDir != "." {
		if err := os.MkdirAll(dbDir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &Persistor{db: db, dbx: sqlx.NewDb(db, "sqlite3")}, nil
}

// DB returns the underlying *sql.DB.
func (p *Persistor) DB() *sql.DB { return p.db }

// DBX returns the *sqlx.DB.
func (p *Persistor) DBX() *sqlx.DB { return p.dbx }

// RunMigrations runs all pending goose migrations from the embedded migrations directory.
func (p *Persistor) RunMigrations() error {
	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}
	if err := goose.Up(p.db, "migrations"); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	return nil
}

// Close closes the database connection.
func (p *Persistor) Close() error {
	if p.db != nil {
		return p.db.Close()
	}
	return nil
}

// SerializeEmbedding converts a float32 slice to the compact BLOB format required by sqlite-vec.
func SerializeEmbedding(embedding []float32) ([]byte, error) {
	return sqlite_vec.SerializeFloat32(embedding)
}
