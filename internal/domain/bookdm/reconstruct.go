package bookdm

// ReconstructBook recreates a Book entity from database data
func ReconstructBook(
	id *BookID,
	title string,
	author string,
	isbn *ISBN,
	totalCopies int,
) (*Book, error) {
	// Use NewBook which already has validation
	return NewBook(id, title, author, isbn, totalCopies)
}

// MustNewBookID creates a BookID from string, panics on error
func MustNewBookID(value string) *BookID {
	id, err := BookIDFromString(value)
	if err != nil {
		panic(err)
	}
	return &id
}

// MustNewISBN creates an ISBN from string, panics on error  
func MustNewISBN(value string) *ISBN {
	isbn, err := NewISBN(value)
	if err != nil {
		panic(err)
	}
	return isbn
}
