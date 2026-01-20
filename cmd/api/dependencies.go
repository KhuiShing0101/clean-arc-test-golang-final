package main

import (
	"database/sql"

	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/application/query/getbook"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/http/controllers"
	queryimpl "github.com/KhuiShing0101/clean-arc-test-golang-final/internal/infrastructure/query"
)

// Dependencies holds all application dependencies
type Dependencies struct {
	BookController *controllers.BookController
	// Add other controllers/services here
}

// SetupDependencies wires up all dependencies
func SetupDependencies(db *sql.DB) *Dependencies {
	// Register QueryService (CQRS Query Side)
	bookQueryService := queryimpl.NewBookQueryService(db)

	// Register use cases
	getBookUseCase := getbook.NewGetBookUseCase(bookQueryService)

	// Register controllers
	bookController := controllers.NewBookController(getBookUseCase)

	return &Dependencies{
		BookController: bookController,
	}
}

// Example usage in main.go:
// db := connectToDatabase()
// deps := SetupDependencies(db)
// setupRoutes(router, deps.BookController)