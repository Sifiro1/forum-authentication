package session

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const (
	cookieName   = "forum_session"
	cookieMaxAge = 86400 * 7 // 7 days
)

// Store handles session storage in DB and cookie.
type Store struct {
	db     *sql.DB
	secret []byte
}

// NewStore creates a session store.
func NewStore(db *sql.DB, secret string) *Store {
	return &Store{db: db, secret: []byte(secret)}
}

// Create creates a new session for userID and sets cookie.
func (s *Store) Create(w http.ResponseWriter, userID string) (string, error) {
	id := uuid.New().String()
	expires := time.Now().Add(cookieMaxAge * time.Second)
	_, err := s.db.Exec(
		"INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)",
		id, userID, expires.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return "", err
	}
	s.setCookie(w, id, expires)
	return id, nil
}

// Get returns userID if the session cookie is valid and not expired.
func (s *Store) Get(r *http.Request) (userID string, err error) {
	cookie, err := r.Cookie(cookieName)
	if err != nil || cookie.Value == "" {
		return "", nil
	}
	id := s.decodeCookie(cookie.Value)
	if id == "" {
		return "", nil
	}
	var uid string
	var expires string
	row := s.db.QueryRow("SELECT user_id, expires_at FROM sessions WHERE id = ?", id)
	if err := row.Scan(&uid, &expires); err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	t, _ := time.Parse(time.RFC3339, expires)
	if time.Now().After(t) {
		_, _ = s.db.Exec("DELETE FROM sessions WHERE id = ?", id)
		return "", nil
	}
	return uid, nil
}

// Destroy removes session and clears cookie.
func (s *Store) Destroy(w http.ResponseWriter, r *http.Request) {
	cookie, _ := r.Cookie(cookieName)
	if cookie != nil && cookie.Value != "" {
		id := s.decodeCookie(cookie.Value)
		if id != "" {
			_, _ = s.db.Exec("DELETE FROM sessions WHERE id = ?", id)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name:   cookieName,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
}

func (s *Store) setCookie(w http.ResponseWriter, sessionID string, expires time.Time) {
	value := s.encodeCookie(sessionID)
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		MaxAge:   cookieMaxAge,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Store) encodeCookie(sessionID string) string {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(sessionID))
	sig := hex.EncodeToString(mac.Sum(nil))
	return base64.URLEncoding.EncodeToString([]byte(sessionID+"."+sig))
}

func (s *Store) decodeCookie(value string) string {
	raw, err := base64.URLEncoding.DecodeString(value)
	if err != nil {
		return ""
	}
	dec := string(raw)
	var id, sig string
	if _, err := fmt.Sscanf(dec, "%[^.].%s", &id, &sig); err != nil {
		return ""
	}
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(id))
	expected := hex.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return ""
	}
	return id
}
