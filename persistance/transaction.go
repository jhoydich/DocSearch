package persistance

import (
	"fmt"

	"github.com/jmoiron/sqlx"
)

// TxFunc is a function that performs operations within a transaction.
type TxFunc func(*sqlx.Tx) error

// WithTransaction executes fn inside a transaction, rolling back on error or panic.
func WithTransaction(db *sqlx.DB, fn TxFunc) error {
	tx, err := db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		}
	}()

	err = fn(tx)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}
