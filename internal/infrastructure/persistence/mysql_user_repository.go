package persistence

import (
	"context"
	"database/sql"
	"time"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/userdm"
)

type MySQLUserRepository struct {
	db *sql.DB
}

func NewMySQLUserRepository(db *sql.DB) *MySQLUserRepository {
	return &MySQLUserRepository{db: db}
}

func (r *MySQLUserRepository) FindByID(ctx context.Context, id *userdm.UserID) (*userdm.User, error) {
	query := "SELECT id, name, email, status, overdue_fees, created_at FROM users WHERE id = ?"

	var userID, name, email, status string
	var overdueFees float64
	var createdAt string
	err := r.db.QueryRowContext(ctx, query, id.Value()).Scan(&userID, &name, &email, &status, &overdueFees, &createdAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Parse created_at timestamp
	parsedTime, err := time.Parse("2006-01-02 15:04:05", createdAt)
	if err != nil {
		return nil, err
	}

	// Reconstruct user entity
	return userdm.ReconstructUser(
		userdm.MustNewUserID(userID),
		name,
		email,
		userdm.UserStatus(status),
		overdueFees,
		parsedTime,
	), nil
}