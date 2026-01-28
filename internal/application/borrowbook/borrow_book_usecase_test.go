package borrowbook_test

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/application/borrowbook"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/application/borrowbook/mocks"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/bookdm"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/loandm"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/userdm"
)

func TestBorrowBookUseCase_Success(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockLoanRepo := mocks.NewMockILoanRepository(ctrl)
	mockTxManager := mocks.NewMockITransactionManager(ctrl)

	useCase := borrowbook.NewBorrowBookUseCase(
		mockUserRepo,
		mockBookRepo,
		mockLoanRepo,
		mockTxManager,
	)

	ctx := context.Background()
	req := &borrowbook.BorrowBookRequest{
		UserID: "12345678",
		BookID: "test-book-123",
	}

	// Create test data
	userID, _ := userdm.NewUserID("12345678")
	user := userdm.NewUser("Test User", "test@example.com")

	bookID, _ := bookdm.BookIDFromString("test-book-123")
	isbn, _ := bookdm.NewISBN("978-0-123456-47-2")
	book, _ := bookdm.NewBook(&bookID, "Test Book", "Test Author", isbn, 3)

	// Setup expectations - transaction wrapper
	mockTxManager.EXPECT().
		WithTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})

	// Setup expectations - repository calls
	mockUserRepo.EXPECT().
		FindByID(gomock.Any(), userID).
		Return(user, nil)

	mockBookRepo.EXPECT().
		FindByID(gomock.Any(), gomock.Any()).
		Return(book, nil)

	mockLoanRepo.EXPECT().
		CountActiveLoansForUser(gomock.Any(), userID).
		Return(0, nil)

	mockLoanRepo.EXPECT().
		CountActiveLoansForBook(gomock.Any(), gomock.Any()).
		Return(0, nil)

	mockLoanRepo.EXPECT().
		Save(gomock.Any(), gomock.Any()).
		Return(nil)

	// Execute
	resp, err := useCase.Execute(ctx, req)

	// Assert
	if err != nil {
		t.Fatalf("Expected success, got error: %v", err)
	}
	if resp == nil {
		t.Fatal("Expected response, got nil")
	}
	if resp.LoanID == "" {
		t.Error("Expected loan ID, got empty string")
	}
	if resp.UserID != "12345678" {
		t.Errorf("Expected UserID '12345678', got '%s'", resp.UserID)
	}
	if resp.BookID != "test-book-123" {
		t.Errorf("Expected BookID 'test-book-123', got '%s'", resp.BookID)
	}
	if resp.BookTitle != "Test Book" {
		t.Errorf("Expected BookTitle 'Test Book', got '%s'", resp.BookTitle)
	}
}

func TestBorrowBookUseCase_UserNotFound(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockLoanRepo := mocks.NewMockILoanRepository(ctrl)
	mockTxManager := mocks.NewMockITransactionManager(ctrl)

	useCase := borrowbook.NewBorrowBookUseCase(
		mockUserRepo,
		mockBookRepo,
		mockLoanRepo,
		mockTxManager,
	)

	ctx := context.Background()
	req := &borrowbook.BorrowBookRequest{
		UserID: "99999999",
		BookID: "test-book-123",
	}

	userID, _ := userdm.NewUserID("99999999")

	// Setup expectations
	mockTxManager.EXPECT().
		WithTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})

	mockUserRepo.EXPECT().
		FindByID(gomock.Any(), userID).
		Return(nil, &userdm.UserNotFoundError{ID: "99999999"})

	// Execute
	_, err := useCase.Execute(ctx, req)

	// Assert
	if err == nil {
		t.Error("Expected error, got nil")
	}
}

func TestBorrowBookUseCase_BookNotFound(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockLoanRepo := mocks.NewMockILoanRepository(ctrl)
	mockTxManager := mocks.NewMockITransactionManager(ctrl)

	useCase := borrowbook.NewBorrowBookUseCase(
		mockUserRepo,
		mockBookRepo,
		mockLoanRepo,
		mockTxManager,
	)

	ctx := context.Background()
	req := &borrowbook.BorrowBookRequest{
		UserID: "12345678",
		BookID: "nonexistent-book",
	}

	userID, _ := userdm.NewUserID("12345678")
	user := userdm.NewUser("Test User", "test@example.com")

	// Setup expectations
	mockTxManager.EXPECT().
		WithTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})

	mockUserRepo.EXPECT().
		FindByID(gomock.Any(), userID).
		Return(user, nil)

	mockBookRepo.EXPECT().
		FindByID(gomock.Any(), gomock.Any()).
		Return(nil, &bookdm.BookNotFoundError{ID: "nonexistent-book"})

	// Execute
	_, err := useCase.Execute(ctx, req)

	// Assert
	if err == nil {
		t.Error("Expected error, got nil")
	}
}

func TestBorrowBookUseCase_UserAtLoanLimit(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockLoanRepo := mocks.NewMockILoanRepository(ctrl)
	mockTxManager := mocks.NewMockITransactionManager(ctrl)

	useCase := borrowbook.NewBorrowBookUseCase(
		mockUserRepo,
		mockBookRepo,
		mockLoanRepo,
		mockTxManager,
	)

	ctx := context.Background()
	req := &borrowbook.BorrowBookRequest{
		UserID: "12345678",
		BookID: "test-book-123",
	}

	userID, _ := userdm.NewUserID("12345678")
	user := userdm.NewUser("Test User", "test@example.com")

	bookID, _ := bookdm.BookIDFromString("test-book-123")
	isbn, _ := bookdm.NewISBN("978-0-123456-47-2")
	book, _ := bookdm.NewBook(&bookID, "Test Book", "Test Author", isbn, 3)

	// Setup expectations
	mockTxManager.EXPECT().
		WithTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})

	mockUserRepo.EXPECT().
		FindByID(gomock.Any(), userID).
		Return(user, nil)

	mockBookRepo.EXPECT().
		FindByID(gomock.Any(), gomock.Any()).
		Return(book, nil)

	mockLoanRepo.EXPECT().
		CountActiveLoansForUser(gomock.Any(), userID).
		Return(5, nil) // User is at limit (MaxLoans = 5)

	mockLoanRepo.EXPECT().
		CountActiveLoansForBook(gomock.Any(), gomock.Any()).
		Return(0, nil)

	// Execute
	_, err := useCase.Execute(ctx, req)

	// Assert
	if err == nil {
		t.Error("Expected UserCannotBorrowError, got nil")
	}
	if _, ok := err.(*borrowbook.UserCannotBorrowError); !ok {
		t.Errorf("Expected UserCannotBorrowError, got %T", err)
	}
}

func TestBorrowBookUseCase_BookNotAvailable(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockLoanRepo := mocks.NewMockILoanRepository(ctrl)
	mockTxManager := mocks.NewMockITransactionManager(ctrl)

	useCase := borrowbook.NewBorrowBookUseCase(
		mockUserRepo,
		mockBookRepo,
		mockLoanRepo,
		mockTxManager,
	)

	ctx := context.Background()
	req := &borrowbook.BorrowBookRequest{
		UserID: "12345678",
		BookID: "test-book-123",
	}

	userID, _ := userdm.NewUserID("12345678")
	user := userdm.NewUser("Test User", "test@example.com")

	bookID, _ := bookdm.BookIDFromString("test-book-123")
	isbn, _ := bookdm.NewISBN("978-0-123456-47-2")
	book, _ := bookdm.NewBook(&bookID, "Test Book", "Test Author", isbn, 3)

	// Setup expectations
	mockTxManager.EXPECT().
		WithTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})

	mockUserRepo.EXPECT().
		FindByID(gomock.Any(), userID).
		Return(user, nil)

	mockBookRepo.EXPECT().
		FindByID(gomock.Any(), gomock.Any()).
		Return(book, nil)

	mockLoanRepo.EXPECT().
		CountActiveLoansForUser(gomock.Any(), userID).
		Return(0, nil)

	mockLoanRepo.EXPECT().
		CountActiveLoansForBook(gomock.Any(), gomock.Any()).
		Return(3, nil) // All 3 copies are borrowed

	// Execute
	_, err := useCase.Execute(ctx, req)

	// Assert
	if err == nil {
		t.Error("Expected BookNotAvailableError, got nil")
	}
	if _, ok := err.(*borrowbook.BookNotAvailableError); !ok {
		t.Errorf("Expected BookNotAvailableError, got %T", err)
	}
}

func TestBorrowBookUseCase_CreatesLoanWithCorrectDueDate(t *testing.T) {
	// Setup
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockUserRepo := mocks.NewMockIUserRepository(ctrl)
	mockBookRepo := mocks.NewMockIBookRepository(ctrl)
	mockLoanRepo := mocks.NewMockILoanRepository(ctrl)
	mockTxManager := mocks.NewMockITransactionManager(ctrl)

	useCase := borrowbook.NewBorrowBookUseCase(
		mockUserRepo,
		mockBookRepo,
		mockLoanRepo,
		mockTxManager,
	)

	ctx := context.Background()
	req := &borrowbook.BorrowBookRequest{
		UserID: "12345678",
		BookID: "test-book-123",
	}

	userID, _ := userdm.NewUserID("12345678")
	user := userdm.NewUser("Test User", "test@example.com")

	bookID, _ := bookdm.BookIDFromString("test-book-123")
	isbn, _ := bookdm.NewISBN("978-0-123456-47-2")
	book, _ := bookdm.NewBook(&bookID, "Test Book", "Test Author", isbn, 3)

	var capturedLoan *loandm.Loan

	// Setup expectations
	mockTxManager.EXPECT().
		WithTransaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})

	mockUserRepo.EXPECT().
		FindByID(gomock.Any(), userID).
		Return(user, nil)

	mockBookRepo.EXPECT().
		FindByID(gomock.Any(), gomock.Any()).
		Return(book, nil)

	mockLoanRepo.EXPECT().
		CountActiveLoansForUser(gomock.Any(), userID).
		Return(0, nil)

	mockLoanRepo.EXPECT().
		CountActiveLoansForBook(gomock.Any(), gomock.Any()).
		Return(0, nil)

	mockLoanRepo.EXPECT().
		Save(gomock.Any(), gomock.Any()).
		Do(func(ctx context.Context, loan *loandm.Loan) {
			capturedLoan = loan
		}).
		Return(nil)

	// Execute
	resp, err := useCase.Execute(ctx, req)

	// Assert
	if err != nil {
		t.Fatalf("Expected success, got error: %v", err)
	}
	if capturedLoan == nil {
		t.Fatal("Expected loan to be saved")
	}

	// Check due date is 14 days from borrowed date
	borrowedAt := capturedLoan.BorrowedAt()
	dueDate := capturedLoan.DueDate()
	expectedDue := borrowedAt.AddDate(0, 0, loandm.LoanPeriodDays)

	if dueDate.Format("2006-01-02") != expectedDue.Format("2006-01-02") {
		t.Errorf("Expected due date %v, got %v", expectedDue, dueDate)
	}

	// Check response
	if resp.BorrowedAt.Format("2006-01-02") != borrowedAt.Format("2006-01-02") {
		t.Errorf("Expected borrowed date %v, got %v", borrowedAt, resp.BorrowedAt)
	}
	if resp.DueDate.Format("2006-01-02") != dueDate.Format("2006-01-02") {
		t.Errorf("Expected due date %v, got %v", dueDate, resp.DueDate)
	}
}
