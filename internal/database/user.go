package database

import (
	"database/sql"
	"forum-authentication/internal/models"
)

// CreateUser inserts a new user (email/password registration).
func CreateUser(email, username, passwordHash string) (int64, error) {
	res, err := DB.Exec(
		"INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)",
		email, username, passwordHash,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// CreateUserOAuth inserts a user from OAuth (provider, provider_id; no password).
func CreateUserOAuth(email, username, provider, providerID string) (int64, error) {
	res, err := DB.Exec(
		"INSERT INTO users (email, username, password_hash, provider, provider_id) VALUES (?, ?, '', ?, ?)",
		email, username, provider, providerID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// UserByEmail returns user by email.
func UserByEmail(email string) (*models.User, error) {
	var u models.User
	var ph sql.NullString
	var prov, provID sql.NullString
	err := DB.QueryRow(
		"SELECT id, email, username, password_hash, COALESCE(provider,''), COALESCE(provider_id,''), created_at FROM users WHERE email = ?",
		email,
	).Scan(&u.ID, &u.Email, &u.Username, &ph, &prov, &provID, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	if ph.Valid {
		u.PasswordHash = ph.String
	}
	if prov.Valid {
		u.Provider = prov.String
	}
	if provID.Valid {
		u.ProviderID = provID.String
	}
	return &u, nil
}

// UserByID returns user by id.
func UserByID(id int) (*models.User, error) {
	var u models.User
	var ph sql.NullString
	var prov, provID sql.NullString
	err := DB.QueryRow(
		"SELECT id, email, username, password_hash, COALESCE(provider,''), COALESCE(provider_id,''), created_at FROM users WHERE id = ?",
		id,
	).Scan(&u.ID, &u.Email, &u.Username, &ph, &prov, &provID, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	if ph.Valid {
		u.PasswordHash = ph.String
	}
	if prov.Valid {
		u.Provider = prov.String
	}
	if provID.Valid {
		u.ProviderID = provID.String
	}
	return &u, nil
}

// UserByProvider returns user by OAuth provider and provider_id.
func UserByProvider(provider, providerID string) (*models.User, error) {
	var u models.User
	var ph sql.NullString
	var prov, provID sql.NullString
	err := DB.QueryRow(
		"SELECT id, email, username, password_hash, provider, provider_id, created_at FROM users WHERE provider = ? AND provider_id = ?",
		provider, providerID,
	).Scan(&u.ID, &u.Email, &u.Username, &ph, &prov, &provID, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	if ph.Valid {
		u.PasswordHash = ph.String
	}
	u.Provider = provider
	u.ProviderID = providerID
	return &u, nil
}

// EmailExists returns true if email is taken.
func EmailExists(email string) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE email = ?", email).Scan(&n)
	return n > 0, err
}

// UsernameExists returns true if username is taken.
func UsernameExists(username string) (bool, error) {
	var n int
	err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE username = ?", username).Scan(&n)
	return n > 0, err
}
