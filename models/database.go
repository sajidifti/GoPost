package models

import (
	"database/sql"

	"blog-api/logger"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

// InitDB initializes the SQLite database
func InitDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./blog.db")
	if err != nil {
		logger.ErrorLogger.Println("Failed to open database:", err)
		return err
	}

	// Test the connection
	if err = db.Ping(); err != nil {
		logger.ErrorLogger.Println("Failed to ping database:", err)
		return err
	}

	// Create posts table if it doesn't exist
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		author TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		logger.ErrorLogger.Println("Failed to create table:", err)
		return err
	}

	logger.InfoLogger.Println("Database initialized successfully")
	return nil
}

// CloseDB closes the database connection
func CloseDB() {
	if db != nil {
		db.Close()
	}
}

// GetDB returns the database instance
func GetDB() *sql.DB {
	return db
}
