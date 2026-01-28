package persistence

import (
	"context"
	"database/sql"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/bookdm"
)

type MySQLBookRepository struct {
	db *sql.DB
}

func NewMySQLBookRepository(db *sql.DB) bookdm.IBookRepository {
	return &MySQLBookRepository{db: db}
}

func (r *MySQLBookRepository) FindByID(ctx context.Context, id *bookdm.BookID) (*bookdm.Book, error) {
	query := "SELECT id, title, author, isbn, total_copies FROM books WHERE id = ?"

	var bookID, title, author, isbn string
	var totalCopies int
	err := r.db.QueryRowContext(ctx, query, id.Value()).Scan(
		&bookID, &title, &author, &isbn, &totalCopies,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	book, err := bookdm.ReconstructBook(
		bookdm.MustNewBookID(bookID),
		title,
		author,
		bookdm.MustNewISBN(isbn),
		totalCopies,
	)
	if err != nil {
		return nil, err
	}

	return book, nil
}