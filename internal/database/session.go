package database

import (
	"database/sql"
	"forum-authentication/internal/models"
	"time"
)

const sessionDuration = 24 * time.Hour

func CreateSession(userID int, sessionID string) error {
	expires := time.Now().Add(sessionDuration)
	_, err := DB.Exec("DELETE FROM sessions WHERE user_id = ?", userID)
	if err != nil {
		return err
	}
	_, err = DB.Exec(
		"INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)",
		sessionID, userID, expires.Format(time.RFC3339),
	)
	return err
}

func SessionByID(id string) (*models.Session, error) {
	var s models.Session
	var expStr string
	err := DB.QueryRow(
		"SELECT id, user_id, expires_at FROM sessions WHERE id = ?",
		id,
	).Scan(&s.ID, &s.UserID, &expStr)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	s.ExpiresAt, _ = time.Parse(time.RFC3339, expStr)
	if time.Now().After(s.ExpiresAt) {
		_ = DeleteSession(id)
		return nil, nil
	}
	return &s, nil
}

func DeleteSession(id string) error {
	_, err := DB.Exec("DELETE FROM sessions WHERE id = ?", id)
	return err
}
