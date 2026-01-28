package loandm

import "context"

type ILoanRepository interface {
	// SSOT: Count active loans from Loan table
	CountActiveLoansForUser(ctx context.Context, userID *UserID) (int, error)
	CountActiveLoansForBook(ctx context.Context, bookID *BookID) (int, error)

	Save(ctx context.Context, loan *Loan) error
}