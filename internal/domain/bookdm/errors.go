package bookdm

import "fmt"

type BookNotFoundError struct {
	ID string
}

func (e *BookNotFoundError) Error() string {
	return fmt.Sprintf("book not found: %s", e.ID)
}
