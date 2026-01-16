package loandm_test

import (
	"testing"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/loandm"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/userdm"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/bookdm"
)

func TestUserCanBorrowWhenAllConditionsMet(t *testing.T) {
	service := loandm.NewLoanEligibilityService()

	// Create Value Objects
	userID := userdm.NewUserID()
	email, err := userdm.NewEmail("john@example.com")
	if err != nil {
		t.Fatal(err)
	}
	u, err := userdm.NewUser(&userID, "John Doe", email, 0, false)
	if err != nil {
		t.Fatal(err)
	}

	bookID := bookdm.NewBookID()
	isbn, err := bookdm.NewISBN("9780134494166")
	if err != nil {
		t.Fatal(err)
	}
	b, err := bookdm.NewBook(&bookID, "Clean Architecture", "Robert Martin", isbn, 3)
	if err != nil {
		t.Fatal(err)
	}

	if !service.CanBorrow(u, b) {
		t.Error("User should be able to borrow")
	}
}

func TestUserCannotBorrowWhenMaxLoansReached(t *testing.T) {
	service := loandm.NewLoanEligibilityService()

	// Create Value Objects
	userID := userdm.NewUserID()
	email, err := userdm.NewEmail("john@example.com")
	if err != nil {
		t.Fatal(err)
	}
	u, err := userdm.NewUser(&userID, "John Doe", email, 5, false)
	if err != nil {
		t.Fatal(err)
	}

	bookID := bookdm.NewBookID()
	isbn, err := bookdm.NewISBN("9780134494166")
	if err != nil {
		t.Fatal(err)
	}
	b, err := bookdm.NewBook(&bookID, "Clean Architecture", "Robert Martin", isbn, 3)
	if err != nil {
		t.Fatal(err)
	}

	if service.CanBorrow(u, b) {
		t.Error("User should not be able to borrow (max loans reached)")
	}
}
