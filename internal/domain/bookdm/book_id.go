package bookdm

import (
	"errors"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/domain/shared"
)

// BookID is the ID for book entity
// WHY type alias? Inherit shared.ID functionality while ensuring type safety
type BookID shared.ID

// NewBookID generates a new BookID
func NewBookID() BookID {
  return BookID(shared.NewID())
}

// BookIDFromString creates a BookID from a string value
func BookIDFromString(value string) (BookID, error) {
  if value == "" {
    return "", errors.New("BookID cannot be empty")
  }
  return BookID(value), nil
}

// Value returns the value as a string
func (id BookID) Value() string {
  return shared.ID(id).Value()
}

// Equals compares value object equality
func (id BookID) Equals(other BookID) bool {
  return shared.ID(id).Equals(shared.ID(other))
}