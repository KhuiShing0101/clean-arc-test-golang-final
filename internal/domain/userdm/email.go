package userdm

import (
  "fmt"
  "regexp"
  "strings"
)

type Email struct {
  value string
}

func NewEmail(value string) (*Email, error) {
  // Validate email format
  matched, err := regexp.MatchString(`^[^\s@]+@[^\s@]+\.[^\s@]+$`, value)
  if err != nil {
    return nil, fmt.Errorf("failed to validate email format: %w", err)
  }
  if !matched {
    return nil, fmt.Errorf("Invalid email format: %s", value)
  }

  return &Email{value: value}, nil
}

func (e *Email) Value() string {
  return e.value
}

func (e *Email) Domain() string {
  parts := strings.Split(e.value, "@")
  return parts[1]  // Part after @
}

func (e *Email) Equals(other *Email) bool {
  return e.value == other.value
}

func (e *Email) String() string {
  return e.value
}
// MustNewEmail creates an Email from string, panics on error
func MustNewEmail(value string) *Email {
	email, err := NewEmail(value)
	if err != nil {
		panic(err)
	}
	return email
}
