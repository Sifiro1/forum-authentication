package middleware

import (
	"forum-authentication/internal/database"
	"net/http"
)

type ContextKey string

const UserIDKey ContextKey = "user_id"

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("session")
		if err != nil || c.Value == "" {
			http.Error(w, "You must be logged in to do this", http.StatusUnauthorized)
			return
		}
		sess, err := database.SessionByID(c.Value)
		if err != nil || sess == nil {
			http.SetCookie(w, &http.Cookie{Name: "session", Value: "", MaxAge: -1, Path: "/"})
			http.Error(w, "Invalid or expired session", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r.WithContext(r.Context()))
	}
}

func UserIDFromRequest(r *http.Request) int {
	c, err := r.Cookie("session")
	if err != nil || c.Value == "" {
		return 0
	}
	sess, err := database.SessionByID(c.Value)
	if err != nil || sess == nil {
		return 0
	}
	return sess.UserID
}
