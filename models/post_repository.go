package models

import (
	"database/sql"
	"time"

	"blog-api/logger"
)

// GetAllPosts retrieves all posts from the database
func GetAllPosts() ([]Post, error) {
	logger.DebugLogger.Println("Fetching all posts from database")
	rows, err := db.Query("SELECT id, title, content, author, created_at, updated_at FROM posts ORDER BY created_at DESC")
	if err != nil {
		logger.ErrorLogger.Println("Error querying posts:", err)
		return nil, err
	}
	defer rows.Close()

	// Initialize with empty slice instead of nil to avoid null in JSON
	posts := make([]Post, 0)
	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Author, &post.CreatedAt, &post.UpdatedAt)
		if err != nil {
			logger.ErrorLogger.Println("Error scanning post:", err)
			return nil, err
		}
		posts = append(posts, post)
	}

	logger.InfoLogger.Printf("Retrieved %d posts\n", len(posts))
	return posts, nil
}

// GetPostByID retrieves a single post by ID
func GetPostByID(id int) (*Post, error) {
	logger.DebugLogger.Printf("Fetching post with ID: %d\n", id)
	var post Post
	err := db.QueryRow("SELECT id, title, content, author, created_at, updated_at FROM posts WHERE id = ?", id).
		Scan(&post.ID, &post.Title, &post.Content, &post.Author, &post.CreatedAt, &post.UpdatedAt)

	if err == sql.ErrNoRows {
		logger.InfoLogger.Printf("Post with ID %d not found\n", id)
		return nil, nil
	}
	if err != nil {
		logger.ErrorLogger.Printf("Error fetching post %d: %v\n", id, err)
		return nil, err
	}

	logger.InfoLogger.Printf("Retrieved post with ID: %d\n", id)
	return &post, nil
}

// CreatePost inserts a new post into the database
func CreatePost(post *Post) error {
	logger.DebugLogger.Printf("Creating post: %s by %s\n", post.Title, post.Author)

	if db == nil {
		logger.ErrorLogger.Println("Database connection is nil")
		return sql.ErrConnDone
	}

	now := time.Now()
	result, err := db.Exec(
		"INSERT INTO posts (title, content, author, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		post.Title, post.Content, post.Author, now, now,
	)
	if err != nil {
		logger.ErrorLogger.Printf("Error inserting post: %v\n", err)
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		logger.ErrorLogger.Printf("Error getting last insert ID: %v\n", err)
		return err
	}

	post.ID = int(id)
	post.CreatedAt = now
	post.UpdatedAt = now

	logger.InfoLogger.Printf("Successfully created post with ID: %d\n", post.ID)
	return nil
}

// UpdatePost updates an existing post
func UpdatePost(id int, post *Post) error {
	logger.DebugLogger.Printf("Updating post with ID: %d\n", id)
	now := time.Now()
	result, err := db.Exec(
		"UPDATE posts SET title = ?, content = ?, author = ?, updated_at = ? WHERE id = ?",
		post.Title, post.Content, post.Author, now, id,
	)
	if err != nil {
		logger.ErrorLogger.Printf("Error updating post %d: %v\n", id, err)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	logger.InfoLogger.Printf("Updated post %d, rows affected: %d\n", id, rowsAffected)
	return nil
}

// DeletePost removes a post from the database
func DeletePost(id int) error {
	logger.DebugLogger.Printf("Deleting post with ID: %d\n", id)
	result, err := db.Exec("DELETE FROM posts WHERE id = ?", id)
	if err != nil {
		logger.ErrorLogger.Printf("Error deleting post %d: %v\n", id, err)
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	logger.InfoLogger.Printf("Deleted post %d, rows affected: %d\n", id, rowsAffected)
	return nil
}
