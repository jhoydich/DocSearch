package persistance

import (
	"embed"
	"fmt"
	"path"
)

//go:embed sql
var sqlFS embed.FS

// GetQuery loads a SQL query from the embedded filesystem.
// table is the table name (e.g. "documents"), queryName is the file stem (e.g. "upsert").
func GetQuery(table, queryName string) (string, error) {
	queryPath := path.Join("sql", table, queryName+".sql")
	data, err := sqlFS.ReadFile(queryPath)
	if err != nil {
		return "", fmt.Errorf("failed to read query %s/%s: %w", table, queryName, err)
	}
	return string(data), nil
}
