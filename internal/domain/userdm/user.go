package userdm

import "errors"

// User Entity - represents a library user
type User struct {
  id               *UserID
  name             string
  email            *Email
  currentLoanCount int
  hasOverdueBooks  bool
}

const MaxLoans = 5

func NewUser(
  id *UserID,
  name string,
  email *Email,
  currentLoanCount int,
  hasOverdueBooks bool,
) (*User, error) {
  if len(name) == 0 {
    return nil, errors.New("name cannot be empty")
  }

  if currentLoanCount < 0 {
    return nil, errors.New("loan count cannot be negative")
  }

  return &User{
    id:               id,
    name:             name,
    email:            email,
    currentLoanCount: currentLoanCount,
    hasOverdueBooks:  hasOverdueBooks,
  }, nil
}

func (u *User) CanBorrowMore() bool {
  return u.currentLoanCount < MaxLoans
}

func (u *User) IncrementLoanCount() {
  u.currentLoanCount++
}

func (u *User) DecrementLoanCount() {
  if u.currentLoanCount > 0 {
    u.currentLoanCount--
  }
}

func (u *User) MarkAsHavingOverdueBooks() {
  u.hasOverdueBooks = true
}

func (u *User) ClearOverdueBooks() {
  u.hasOverdueBooks = false
}

// Getters (Go convention: no "Get" prefix)
func (u *User) Id() *UserID {
  return u.id
}

func (u *User) Name() string {
  return u.name
}

func (u *User) Email() *Email {
  return u.email
}

func (u *User) CurrentLoanCount() int {
  return u.currentLoanCount
}

func (u *User) HasOverdueBooks() bool {
  return u.hasOverdueBooks
}

func (u *User) MaxLoans() int {
  return MaxLoans
}