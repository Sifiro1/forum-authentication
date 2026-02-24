package database

import (
	"database/sql"
	"fmt"
	"strings"
)

var dbPath = "forum.db"

// driverName: "sqlite3" with CGO, "sqlite" with pure Go (see driver_*.go).
var driverName = "sqlite"

// DB holds the database connection.
var DB *sql.DB

// SetDBPath sets the database path before Init (e.g. from config).
func SetDBPath(path string) { dbPath = path }

// Init opens the database and runs migrations.
func Init() error {
	openPath := dbPath
	if driverName == "sqlite" {
		openPath = dbPath + "?_pragma=foreign_keys(1)"
	}
	var err error
	DB, err = sql.Open(driverName, openPath)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	if err = DB.Ping(); err != nil {
		return fmt.Errorf("ping db: %w", err)
	}
	return Migrate()
}

// Migrate creates all tables (CREATE queries).
func Migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			username TEXT NOT NULL,
			password_hash TEXT,
			provider TEXT,
			provider_id TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL,
			expires_at DATETIME NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS post_categories (
			post_id INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (category_id) REFERENCES categories(id)
		)`,
		`CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS post_likes (
			user_id INTEGER NOT NULL,
			post_id INTEGER NOT NULL,
			value INTEGER NOT NULL CHECK (value IN (1, -1)),
			PRIMARY KEY (user_id, post_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (post_id) REFERENCES posts(id)
		)`,
		`CREATE TABLE IF NOT EXISTS comment_likes (
			user_id INTEGER NOT NULL,
			comment_id INTEGER NOT NULL,
			value INTEGER NOT NULL CHECK (value IN (1, -1)),
			PRIMARY KEY (user_id, comment_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (comment_id) REFERENCES comments(id)
		)`,
	}
	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	// Add columns if old tables exist without them (idempotent)
	_ = addUsersColumnsIfNeeded()
	_ = addPostsColumnsIfNeeded()
	return seedCategories()
}

func addUsersColumnsIfNeeded() error {
	_, err := DB.Exec("ALTER TABLE users ADD COLUMN username TEXT")
	if err != nil && !isDuplicateColumn(err) {
		return err
	}
	_, _ = DB.Exec("UPDATE users SET username = email WHERE username IS NULL OR username = ''")
	_, err = DB.Exec("ALTER TABLE users ADD COLUMN provider TEXT")
	if err != nil && !isDuplicateColumn(err) {
		return err
	}
	_, err = DB.Exec("ALTER TABLE users ADD COLUMN provider_id TEXT")
	if err != nil && !isDuplicateColumn(err) {
		return err
	}
	return nil
}

func addPostsColumnsIfNeeded() error {
	_, err := DB.Exec("ALTER TABLE posts ADD COLUMN title TEXT")
	if err != nil && !isDuplicateColumn(err) {
		return err
	}
	_, _ = DB.Exec("UPDATE posts SET title = COALESCE(SUBSTR(content, 1, 80), '') WHERE title IS NULL OR title = ''")
	return nil
}

func isDuplicateColumn(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "duplicate column name")
}

func seedCategories() error {
	cats := []string{"General", "Tech", "Sports", "Music", "Gaming"}
	for _, name := range cats {
		_, err := DB.Exec("INSERT OR IGNORE INTO categories (name) VALUES (?)", name)
		if err != nil {
			return err
		}
	}
	return nil
}

// Close closes the database connection.
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
