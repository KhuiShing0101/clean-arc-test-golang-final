package main

import (
	"github.com/gorilla/mux"
	"github.com/KhuiShing0101/clean-arc-test-golang-final/internal/http/controllers"
)

func setupRoutes(r *mux.Router, controller *controllers.BookController) {
	// Route with path parameter
	r.HandleFunc("/books/{bookID}", controller.GetBook).Methods("GET")

	// API prefix
	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/books/{bookID}", controller.GetBook).Methods("GET")
}