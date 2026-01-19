package errors

import "fmt"

// DomainError represents domain-specific errors
type DomainError struct {
	message string
}

// NewDomainError creates a new domain error
func NewDomainError(message string) *DomainError {
	return &DomainError{message: message}
}

// Error implements error interface
func (e *DomainError) Error() string {
	return fmt.Sprintf("Domain error: %s", e.message)
}

// ValidationError represents validation errors
type ValidationError struct {
	field   string
	message string
}

// NewValidationError creates a new validation error
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		field:   field,
		message: message,
	}
}

// Error implements error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("Validation error [%s]: %s", e.field, e.message)
}
