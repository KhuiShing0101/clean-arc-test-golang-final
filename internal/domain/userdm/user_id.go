package userdm

import (
	"errors"
	"fmt"
	"math/rand"
	"regexp"
	"strconv"
	"time"
)

type UserID struct {
	value string
}

// NewUserId creates a UserID with validation (8 digits)
func NewUserID(value string) (*UserID, error) {
	matched, err := regexp.MatchString(`^\d{8}$`, value)
	if err != nil {
		return nil, fmt.Errorf("failed to validate UserID format: %w", err)
	}
	if !matched {
		return nil, errors.New("UserID must be exactly 8 digits. Got: " + value)
	}
	return &UserID{value: value}, nil
}

// GenerateUserId creates a random 8-digit UserID
func GenerateUserID() *UserID {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	randomId := r.Intn(90000000) + 10000000
	return &UserID{value: strconv.Itoa(randomId)}
}

func (u *UserID) Value() string {
	return u.value
}

func (u *UserID) Equals(other *UserID) bool {
	return u.value == other.value
}

func (u *UserID) String() string {
	return u.value
}

// MustNewUserID creates a UserID or panics if validation fails
func MustNewUserID(value string) *UserID {
	id, err := NewUserID(value)
	if err != nil {
		panic(err)
	}
	return id
}