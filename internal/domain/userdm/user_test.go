package userdm_test

import (
	"testing"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/userdm"
)

func TestCanCreateValidUser(t *testing.T) {
	// Create Value Objects
	userID := userdm.NewUserID()
	email, err := userdm.NewEmail("john@example.com")
	if err != nil {
		t.Fatal(err)
	}

	u, err := userdm.NewUser(&userID, "John Doe", email, 0, false)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	// ID should be auto-generated ULID (26 characters)
	if len(u.Id().Value()) != 26 {
		t.Errorf("Expected ULID length 26, got %d", len(u.Id().Value()))
	}
	if u.Name() != "John Doe" {
		t.Errorf("Expected name 'John Doe', got '%s'", u.Name())
	}
	if u.Email().Value() != "john@example.com" {
		t.Errorf("Expected email 'john@example.com', got '%s'", u.Email().Value())
	}
}

func TestCannotBorrowMoreWhenMaxLoansReached(t *testing.T) {
	userID := userdm.NewUserID()
	email, err := userdm.NewEmail("john@example.com")
	if err != nil {
		t.Fatal(err)
	}
	u, err := userdm.NewUser(&userID, "John Doe", email, 5, false)
	if err != nil {
		t.Fatal(err)
	}

	if u.CanBorrowMore() {
		t.Error("User should not be able to borrow more (max loans reached)")
	}
}

func TestCanBorrowMoreWhenUnderLimit(t *testing.T) {
	userID := userdm.NewUserID()
	email, err := userdm.NewEmail("john@example.com")
	if err != nil {
		t.Fatal(err)
	}
	u, err := userdm.NewUser(&userID, "John Doe", email, 2, false)
	if err != nil {
		t.Fatal(err)
	}

	if !u.CanBorrowMore() {
		t.Error("User should be able to borrow more")
	}
}
