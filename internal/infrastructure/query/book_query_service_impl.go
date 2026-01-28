package query

import (
	"database/sql"
	appquery "github.com/KhuiShing0101/clean-arc-test-golang-final/internal/application/query"
)

// BookQueryServiceImpl implements BookQueryService interface
type BookQueryServiceImpl struct {
	db *sql.DB
}

func NewBookQueryService(db *sql.DB) *BookQueryServiceImpl {
	return &BookQueryServiceImpl{db: db}
}

func (s *BookQueryServiceImpl) GetBookByID(bookID string) (*appquery.BookReadModel, error) {
	// Single JOIN query - efficient!
	query := `
		SELECT
			b.id,
			b.isbn,
			b.title,
			b.author,
			l.id as loan_id,
			l.user_id,
			l.borrowed_at,
			l.due_date
		FROM books b
		LEFT JOIN loans l ON b.id = l.book_id
			AND l.returned_at IS NULL
		WHERE b.id = ?
	`

	var (
		id, isbn, title, author string
		loanID, userID          sql.NullString
		borrowedAt, dueDate     sql.NullString
	)

	err := s.db.QueryRow(query, bookID).Scan(
		&id, &isbn, &title, &author,
		&loanID, &userID, &borrowedAt, &dueDate,
	)

	if err == sql.ErrNoRows {
		return nil, nil  // Book not found
	}
	if err != nil {
		return nil, err
	}

	// Build Read Model directly from query result
	var currentLoan *appquery.LoanReadModel
	if loanID.Valid {
		currentLoan = &appquery.LoanReadModel{
			LoanID:       loanID.String,
			UserID:       userID.String,
			BorrowedDate: borrowedAt.String,
			DueDate:      dueDate.String,
		}
	}

	return &appquery.BookReadModel{
		ID:          id,
		ISBN:        isbn,
		Title:       title,
		Author:      author,
		IsAvailable: currentLoan == nil,  // Single Source of Truth!
		CurrentLoan: currentLoan,
	}, nil
}

func (s *BookQueryServiceImpl) ListBooks() ([]*appquery.BookReadModel, error) {
	// Will implement in Lesson 6
	return []*appquery.BookReadModel{}, nil
}