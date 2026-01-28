package getbook_test

import (
	"testing"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/application/query/getbook"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/application/query"
)

// Mock QueryService for testing
type mockQueryService struct {
	bookReadModel *query.BookReadModel
	err           error
}

func (m *mockQueryService) GetBookByID(bookID string) (*query.BookReadModel, error) {
	return m.bookReadModel, m.err
}

func (m *mockQueryService) ListBooks() ([]*query.BookReadModel, error) {
	return nil, nil
}

func TestGetBookUseCase_ReturnsBookWhenAvailable(t *testing.T) {
	// Arrange
	mockService := &mockQueryService{
		bookReadModel: &query.BookReadModel{
			ID:          "b-12345",
			ISBN:        "978-0-123456-78-9",
			Title:       "Clean Architecture",
			Author:      "Robert C. Martin",
			IsAvailable: true,
			CurrentLoan: nil,
		},
	}

	useCase := getbook.NewGetBookUseCase(mockService)
	request, err := getbook.NewGetBookRequest("b-12345")
	if err != nil {
		t.Fatal(err)
	}

	// Act
	response := useCase.Execute(request)

	// Assert
	if !response.Success {
		t.Errorf("Expected success, got failure: %v", *response.ErrorMessage)
	}
	if response.Data == nil {
		t.Error("Expected book data, got nil")
	}
	if response.Data.ID != "b-12345" {
		t.Errorf("Expected book ID 'b-12345', got %s", response.Data.ID)
	}
	if response.Data.CurrentLoan != nil {
		t.Error("Expected no current loan")
	}
}

func TestGetBookUseCase_ReturnsBookWithLoanWhenBorrowed(t *testing.T) {
	// Arrange
	mockService := &mockQueryService{
		bookReadModel: &query.BookReadModel{
			ID:          "b-12345",
			ISBN:        "978-0-123456-78-9",
			Title:       "Domain-Driven Design",
			Author:      "Eric Evans",
			IsAvailable: false,
			CurrentLoan: &query.LoanReadModel{
				LoanID:       "l-111",
				UserID:       "u-222",
				BorrowedDate: "2024-01-01",
				DueDate:      "2024-01-15",
			},
		},
	}

	useCase := getbook.NewGetBookUseCase(mockService)
	request, err := getbook.NewGetBookRequest("b-12345")
	if err != nil {
		t.Fatal(err)
	}

	// Act
	response := useCase.Execute(request)

	// Assert
	if !response.Success {
		t.Errorf("Expected success, got failure")
	}
	if response.Data.CurrentLoan == nil {
		t.Error("Expected current loan, got nil")
	}
}

func TestGetBookUseCase_ReturnsErrorWhenBookNotFound(t *testing.T) {
	// Arrange
	mockService := &mockQueryService{
		bookReadModel: nil, // Book not found
	}

	useCase := getbook.NewGetBookUseCase(mockService)
	request, err := getbook.NewGetBookRequest("b-99999")
	if err != nil {
		t.Fatal(err)
	}

	// Act
	response := useCase.Execute(request)

	// Assert
	if response.Success {
		t.Error("Expected failure, got success")
	}
	if *response.ErrorMessage != "Book not found" {
		t.Errorf("Expected 'Book not found', got %s", *response.ErrorMessage)
	}
}

func TestGetBookRequest_RejectsEmptyBookId(t *testing.T) {
	// Act
	_, err := getbook.NewGetBookRequest("")

	// Assert
	if err == nil {
		t.Error("Expected error for empty book ID")
	}
}