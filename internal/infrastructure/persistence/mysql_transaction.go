package persistence

import (
	"database/sql"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/shared"
)

// MySQLTransactionManager - Real database transaction implementation
// Provides ACID properties with BEGIN/COMMIT/ROLLBACK
type MySQLTransactionManager struct {
	db *sql.DB
}

// NewMySQLTransactionManager creates a new MySQL transaction manager
func NewMySQLTransactionManager(db *sql.DB) shared.TransactionManager {
	return &MySQLTransactionManager{db: db}
}

// RunInTransaction executes function within a database transaction
func (tm *MySQLTransactionManager) RunInTransaction(fn func() error) error {
	// BEGIN TRANSACTION
	tx, err := tm.db.Begin()
	if err != nil {
		return err
	}

	// Execute the business logic
	err = fn()

	if err != nil {
		// ROLLBACK on error
		tx.Rollback()
		return err
	}

	// COMMIT if successful
	return tx.Commit()
}