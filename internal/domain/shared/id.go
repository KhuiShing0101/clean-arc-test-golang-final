package shared

import (
  "crypto/rand"
  "time"

  "github.com/oklog/ulid/v2"
)

// ID is a common ID type for all entities
// WHY type alias? Balance between simplicity and type safety
type ID string

// NewID generates a ULID and returns a new ID
// WHY ULID? Sortable and guaranteed unique
func NewID() ID {
  ms := ulid.Timestamp(time.Now())
  id, err := ulid.New(ms, rand.Reader)
  if err != nil {
    panic(err)
  }
  return ID(id.String())
}

// Value returns the value as a string
// Returns primitive for database/API use
func (id ID) Value() string {
  return string(id)
}

// Equals compares value object equality
func (id ID) Equals(other ID) bool {
  return id == other
}

// String implements fmt.Stringer interface
func (id ID) String() string {
  return string(id)
}