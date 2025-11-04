package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"blog-api/logger"
	"blog-api/models"

	"github.com/gorilla/mux"
)

// GetPosts handles GET /posts - retrieve all posts
func GetPosts(w http.ResponseWriter, r *http.Request) {
	logger.InfoLogger.Printf("GET /posts - Request from %s\n", r.RemoteAddr)
	posts, err := models.GetAllPosts()
	if err != nil {
		logger.ErrorLogger.Printf("Error getting posts: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
	logger.InfoLogger.Printf("GET /posts - Returned %d posts\n", len(posts))
}

// GetPost handles GET /posts/{id} - retrieve a single post
func GetPost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		logger.ErrorLogger.Printf("Invalid post ID in request: %s\n", vars["id"])
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	logger.InfoLogger.Printf("GET /posts/%d - Request from %s\n", id, r.RemoteAddr)
	post, err := models.GetPostByID(id)
	if err != nil {
		logger.ErrorLogger.Printf("Error getting post %d: %v\n", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if post == nil {
		logger.InfoLogger.Printf("GET /posts/%d - Post not found\n", id)
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
	logger.InfoLogger.Printf("GET /posts/%d - Success\n", id)
}

// CreatePost handles POST /posts - create a new post
func CreatePost(w http.ResponseWriter, r *http.Request) {
	logger.InfoLogger.Printf("POST /posts - Request from %s\n", r.RemoteAddr)
	var post models.Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		logger.ErrorLogger.Printf("Invalid request body: %v\n", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if post.Title == "" || post.Content == "" || post.Author == "" {
		logger.ErrorLogger.Println("Missing required fields in post creation")
		http.Error(w, "Title, content, and author are required", http.StatusBadRequest)
		return
	}

	logger.DebugLogger.Printf("Creating post: %s by %s\n", post.Title, post.Author)
	if err := models.CreatePost(&post); err != nil {
		logger.ErrorLogger.Printf("Error creating post: %v\n", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(post)
	logger.InfoLogger.Printf("POST /posts - Successfully created post with ID: %d\n", post.ID)
}

// UpdatePost handles PUT /posts/{id} - update an existing post
func UpdatePost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		logger.ErrorLogger.Printf("Invalid post ID in request: %s\n", vars["id"])
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	logger.InfoLogger.Printf("PUT /posts/%d - Request from %s\n", id, r.RemoteAddr)

	// Check if post exists
	existingPost, err := models.GetPostByID(id)
	if err != nil {
		logger.ErrorLogger.Printf("Error checking if post %d exists: %v\n", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if existingPost == nil {
		logger.InfoLogger.Printf("PUT /posts/%d - Post not found\n", id)
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	var post models.Post
	if err := json.NewDecoder(r.Body).Decode(&post); err != nil {
		logger.ErrorLogger.Printf("Invalid request body: %v\n", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if post.Title == "" || post.Content == "" || post.Author == "" {
		logger.ErrorLogger.Println("Missing required fields in post update")
		http.Error(w, "Title, content, and author are required", http.StatusBadRequest)
		return
	}

	if err := models.UpdatePost(id, &post); err != nil {
		logger.ErrorLogger.Printf("Error updating post %d: %v\n", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get updated post to return
	updatedPost, err := models.GetPostByID(id)
	if err != nil {
		logger.ErrorLogger.Printf("Error retrieving updated post %d: %v\n", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedPost)
	logger.InfoLogger.Printf("PUT /posts/%d - Successfully updated\n", id)
}

// DeletePost handles DELETE /posts/{id} - delete a post
func DeletePost(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		logger.ErrorLogger.Printf("Invalid post ID in request: %s\n", vars["id"])
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	logger.InfoLogger.Printf("DELETE /posts/%d - Request from %s\n", id, r.RemoteAddr)

	// Check if post exists
	existingPost, err := models.GetPostByID(id)
	if err != nil {
		logger.ErrorLogger.Printf("Error checking if post %d exists: %v\n", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if existingPost == nil {
		logger.InfoLogger.Printf("DELETE /posts/%d - Post not found\n", id)
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	if err := models.DeletePost(id); err != nil {
		logger.ErrorLogger.Printf("Error deleting post %d: %v\n", id, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	logger.InfoLogger.Printf("DELETE /posts/%d - Successfully deleted\n", id)
}
