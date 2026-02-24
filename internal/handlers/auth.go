package handlers

import (
	"forum-authentication/internal/database"
	"forum-authentication/internal/middleware"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func GetRegister(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/register" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	if middleware.UserIDFromRequest(r) != 0 {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	googleOK, githubOK := oauthEnabled()
	renderPage(w, map[string]interface{}{
		"LoggedIn":           false,
		"GoogleOAuthEnabled": googleOK,
		"GitHubOAuthEnabled": githubOK,
		"OAuthHintNeeded":    !googleOK && !githubOK,
	}, "register")
}

func PostRegister(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/register" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	if email == "" || username == "" || password == "" {
		googleOK, githubOK := oauthEnabled()
		renderPage(w, map[string]interface{}{
			"Error":              "All fields are required",
			"LoggedIn":           false,
			"GoogleOAuthEnabled": googleOK,
			"GitHubOAuthEnabled": githubOK,
			"OAuthHintNeeded":    !googleOK && !githubOK,
		}, "register")
		return
	}

	exists, err := database.EmailExists(email)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if exists {
		googleOK, githubOK := oauthEnabled()
		renderPage(w, map[string]interface{}{
			"Error":              "Email is already taken",
			"LoggedIn":           false,
			"GoogleOAuthEnabled": googleOK,
			"GitHubOAuthEnabled": githubOK,
			"OAuthHintNeeded":    !googleOK && !githubOK,
		}, "register")
		return
	}
	exists, err = database.UsernameExists(username)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if exists {
		googleOK, githubOK := oauthEnabled()
		renderPage(w, map[string]interface{}{
			"Error":              "Username is already taken",
			"LoggedIn":           false,
			"GoogleOAuthEnabled": googleOK,
			"GitHubOAuthEnabled": githubOK,
			"OAuthHintNeeded":    !googleOK && !githubOK,
		}, "register")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	_, err = database.CreateUser(email, username, string(hash))
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/login", http.StatusFound)
}

func GetLogin(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/login" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	if middleware.UserIDFromRequest(r) != 0 {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	googleOK, githubOK := oauthEnabled()
	errorMsg := r.URL.Query().Get("error")
	if errorMsg == "google_not_configured" {
		errorMsg = ""
	}
	if errorMsg == "github_not_configured" {
		errorMsg = ""
	}
	renderPage(w, map[string]interface{}{
		"Error":              errorMsg,
		"LoggedIn":           false,
		"GoogleOAuthEnabled": googleOK,
		"GitHubOAuthEnabled": githubOK,
		"OAuthHintNeeded":    !googleOK && !githubOK,
	}, "login")
}

func PostLogin(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/login" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if email == "" || password == "" {
		googleOK, githubOK := oauthEnabled()
		renderPage(w, map[string]interface{}{
			"Error":              "Email and password are required",
			"LoggedIn":           false,
			"GoogleOAuthEnabled": googleOK,
			"GitHubOAuthEnabled": githubOK,
			"OAuthHintNeeded":    !googleOK && !githubOK,
		}, "login")
		return
	}

	user, err := database.UserByEmail(email)
	if err != nil || user == nil {
		googleOK, githubOK := oauthEnabled()
		renderPage(w, map[string]interface{}{
			"Error":              "Invalid email or password",
			"LoggedIn":           false,
			"GoogleOAuthEnabled": googleOK,
			"GitHubOAuthEnabled": githubOK,
			"OAuthHintNeeded":    !googleOK && !githubOK,
		}, "login")
		return
	}
	if user.PasswordHash == "" {
		googleOK, githubOK := oauthEnabled()
		renderPage(w, map[string]interface{}{
			"Error":              "This account uses Google or GitHub login.",
			"LoggedIn":           false,
			"GoogleOAuthEnabled": googleOK,
			"GitHubOAuthEnabled": githubOK,
			"OAuthHintNeeded":    !googleOK && !githubOK,
		}, "login")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		googleOK, githubOK := oauthEnabled()
		renderPage(w, map[string]interface{}{
			"Error":              "Invalid email or password",
			"LoggedIn":           false,
			"GoogleOAuthEnabled": googleOK,
			"GitHubOAuthEnabled": githubOK,
			"OAuthHintNeeded":    !googleOK && !githubOK,
		}, "login")
		return
	}

	sessionID := uuid.New().String()
	if err := database.CreateSession(user.ID, sessionID); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    sessionID,
		Path:     "/",
		MaxAge:   86400,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

func Logout(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/logout" || (r.Method != http.MethodPost && r.Method != http.MethodGet) {
		http.NotFound(w, r)
		return
	}
	c, _ := r.Cookie("session")
	if c != nil && c.Value != "" {
		_ = database.DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", MaxAge: -1, Path: "/"})
	http.Redirect(w, r, "/", http.StatusFound)
}
