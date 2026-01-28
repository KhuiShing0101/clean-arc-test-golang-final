package borrowbook

//go:generate mockgen -destination=mocks/mock_repositories.go -package=mocks . IUserRepository,IBookRepository,ILoanRepository,ITransactionManager

import (
	"context"
	"time"

	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/userdm"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/bookdm"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/loandm"
)

// Repository interfaces (defined in domain layer)
type IUserRepository interface {
	FindByID(ctx context.Context, id *userdm.UserID) (*userdm.User, error)
}

type IBookRepository interface {
	FindByID(ctx context.Context, id *bookdm.BookID) (*bookdm.Book, error)
}

type ILoanRepository interface {
	CountActiveLoansForUser(ctx context.Context, userID *userdm.UserID) (int, error)
	CountActiveLoansForBook(ctx context.Context, bookID *bookdm.BookID) (int, error)
	Save(ctx context.Context, loan *loandm.Loan) error
}

// Transaction manager interface (implementation in infra layer later)
type ITransactionManager interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type BorrowBookUseCase struct {
	userRepo    IUserRepository
	bookRepo    IBookRepository
	loanRepo    ILoanRepository
	txManager   ITransactionManager
}

func NewBorrowBookUseCase(
	userRepo IUserRepository,
	bookRepo IBookRepository,
	loanRepo ILoanRepository,
	txManager ITransactionManager,
) *BorrowBookUseCase {
	return &BorrowBookUseCase{
		userRepo:  userRepo,
		bookRepo:  bookRepo,
		loanRepo:  loanRepo,
		txManager: txManager,
	}
}

// Execute - borrows a book - coordinates multiple entities within transaction
func (uc *BorrowBookUseCase) Execute(ctx context.Context, req *BorrowBookRequest) (*BorrowBookResponse, error) {
	var response *BorrowBookResponse

	// Begin transaction
	err := uc.txManager.WithTransaction(ctx, func(txCtx context.Context) error {
		// 1. Create user ID
		userID, err := userdm.NewUserID(req.UserID)
		if err != nil {
			return err
		}

		// 2. Fetch user entity
		user, err := uc.userRepo.FindByID(txCtx, userID)
		if err != nil {
			return err
		}

		// 3. Create book ID
		bookID, err := bookdm.BookIDFromString(req.BookID)
		if err != nil {
			return err
		}

		// 4. Fetch book entity
		book, err := uc.bookRepo.FindByID(txCtx, &bookID)
		if err != nil {
			return err
		}

		// 5. Count active loans (SSOT)
		userCurrentLoans, err := uc.loanRepo.CountActiveLoansForUser(txCtx, userID)
		if err != nil {
			return err
		}

		bookActiveLoans, err := uc.loanRepo.CountActiveLoansForBook(txCtx, &bookID)
		if err != nil {
			return err
		}

		// 6. Validate business rules
		if !user.CanBorrow(userCurrentLoans) {
			return &UserCannotBorrowError{UserID: req.UserID}
		}

		if !book.IsAvailable(bookActiveLoans) {
			return &BookNotAvailableError{BookID: req.BookID}
		}

		// 7. Create new loan entity
		loanID := loandm.NewLoanID()
		loan := loandm.NewLoan(
			&loanID,
			userID,
			&bookID,
			time.Now(),
			nil,
		)

		// 8. Save only Loan (No User/Book updates - SSOT!)
		if err := uc.loanRepo.Save(txCtx, loan); err != nil {
			return err
		}

		// 9. Create response
		response = &BorrowBookResponse{
			LoanID:     loan.Id().Value(),
			UserID:     req.UserID,
			BookID:     req.BookID,
			BookTitle:  book.Title(),
			BorrowedAt: loan.BorrowedAt(),
			DueDate:    loan.DueDate(),
		}
		return nil
	})

	// Commit transaction (or rollback on failure)
	if err != nil {
		return nil, err
	}

	return response, nil
}

// Custom errors
type UserCannotBorrowError struct {
	UserID string
}

func (e *UserCannotBorrowError) Error() string {
	return "user cannot borrow: limit reached"
}

type BookNotAvailableError struct {
	BookID string
}

func (e *BookNotAvailableError) Error() string {
	return "book is not available"
}