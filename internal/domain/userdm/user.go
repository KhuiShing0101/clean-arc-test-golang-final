package userdm

import (
	"errors"
	"time"
)

type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusSuspended UserStatus = "suspended"
)

type User struct {
	id                 *UserID
	name               string
	email              string
	status             UserStatus
	currentLoanCount int
	overdueFees        float64
	createdAt          time.Time
}

const MaxLoans = 5

// NewUser creates a new active user
func NewUser(name, email string) *User {
	return &User{
		id:                 GenerateUserID(),
		name:               name,
		email:              email,
		status:             UserStatusActive,
		currentLoanCount: 0,
		overdueFees:        0,
		createdAt:          time.Now(),
	}
}

// ReconstructUser rebuilds user from persistence
func ReconstructUser(
	id *UserID,
	name, email string,
	status UserStatus,
	currentLoanCount int,
	overdueFees float64,
	createdAt time.Time,
) *User {
	return &User{id, name, email, status, currentLoanCount, overdueFees, createdAt}
}

func (u *User) CanBorrow() bool {
	if u.status == UserStatusSuspended {
		return false
	}
	if u.currentLoanCount >= MaxLoans {
		return false
	}
	if u.overdueFees > 0 {
		return false
	}
	return true
}

func (u *User) BorrowBook() (*User, error) {
	if !u.CanBorrow() {
		return nil, errors.New("user cannot borrow more books")
	}
	return &User{
		id:                 u.id,
		name:               u.name,
		email:              u.email,
		status:             u.status,
		currentLoanCount: u.currentLoanCount + 1,
		overdueFees:        u.overdueFees,
		createdAt:          u.createdAt,
	}, nil
}

func (u *User) ReturnBook() (*User, error) {
	if u.currentLoanCount == 0 {
		return nil, errors.New("user has no books to return")
	}
	return &User{
		id:                 u.id,
		name:               u.name,
		email:              u.email,
		status:             u.status,
		currentLoanCount: u.currentLoanCount - 1,
		overdueFees:        u.overdueFees,
		createdAt:          u.createdAt,
	}, nil
}

func (u *User) AddOverdueFee(amount float64) (*User, error) {
	if amount <= 0 {
		return nil, errors.New("overdue fee must be greater than 0")
	}
	return &User{
		id:                 u.id,
		name:               u.name,
		email:              u.email,
		status:             u.status,
		currentLoanCount: u.currentLoanCount,
		overdueFees:        u.overdueFees + amount,
		createdAt:          u.createdAt,
	}, nil
}

// Immutable state change: Pay overdue fee
func (u *User) PayOverdueFee(amount float64) (*User, error) {
	if amount < 0 {
		return nil, errors.New("payment amount cannot be negative")
	}
	if amount > u.overdueFees {
		return nil, errors.New("payment exceeds current overdue fees")
	}
	return &User{
		id:                 u.id,
		name:               u.name,
		email:              u.email,
		status:             u.status,
		currentLoanCount: u.currentLoanCount,
		overdueFees:        u.overdueFees - amount,
		createdAt:          u.createdAt,
	}, nil
}

// Getter methods for external packages
func (u *User) Id() *UserID {
	return u.id
}

func (u *User) Name() string {
	return u.name
}

func (u *User) Email() string {
	return u.email
}

func (u *User) Status() UserStatus {
	return u.status
}

func (u *User) CurrentLoanCount() int {
	return u.currentLoanCount
}

func (u *User) OverdueFees() float64 {
	return u.overdueFees
}

func (u *User) CreatedAt() time.Time {
	return u.createdAt
}

// CanBorrowMore checks if user can borrow more books
func (u *User) CanBorrowMore() bool {
	return u.currentLoanCount < MaxLoans
}

// HasOverdueBooks checks if user has overdue books (overdue fees > 0)
func (u *User) HasOverdueBooks() bool {
	return u.overdueFees > 0
}
