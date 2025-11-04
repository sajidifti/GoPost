package main

import (
	"log"
	"net/http"

	"blog-api/handlers"
	"blog-api/logger"
	"blog-api/models"

	"github.com/gorilla/mux"
)

func main() {
	// Initialize logger
	logger.Init()
	defer logger.Close()
	logger.InfoLogger.Println("Starting Blog API application...")

	// Initialize database
	if err := models.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer models.CloseDB()

	// Setup router
	router := mux.NewRouter()

	// Blog post routes
	router.HandleFunc("/posts", handlers.GetPosts).Methods("GET")
	router.HandleFunc("/posts/{id}", handlers.GetPost).Methods("GET")
	router.HandleFunc("/posts", handlers.CreatePost).Methods("POST")
	router.HandleFunc("/posts/{id}", handlers.UpdatePost).Methods("PUT")
	router.HandleFunc("/posts/{id}", handlers.DeletePost).Methods("DELETE")

	// Start server
	logger.InfoLogger.Println("Server starting on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		logger.ErrorLogger.Fatal("Server failed to start:", err)
	}
}
