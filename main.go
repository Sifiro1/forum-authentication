package main

import (
	"context"
	"fmt"
	"forum-authentication/internal/auth"
	"forum-authentication/internal/config"
	"forum-authentication/internal/database"
	"forum-authentication/internal/handlers"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

func main() {
	// If templates/ not in cwd, switch to executable directory (so ".\forum.exe" finds templates)
	if _, err := os.Stat("templates"); os.IsNotExist(err) {
		if exe, err := os.Executable(); err == nil {
			if dir := filepath.Dir(exe); dir != "" {
				_ = os.Chdir(dir)
			}
		}
	}
	if err := handlers.LoadTemplates(); err != nil {
		log.Fatal("templates:", err)
	}

	// Load .env from cwd and from exe directory (and env.txt as fallback on Windows)
	exeDir := ""
	if exe, err := os.Executable(); err == nil {
		exeDir = filepath.Dir(exe)
	}
	if cwd, _ := os.Getwd(); cwd != "" {
		log.Printf("Working dir: %s", cwd)
	}
	loaded := config.LoadEnv(".env")
	if exeDir != "" {
		for _, name := range []string{".env", "env.txt"} {
			if config.LoadEnv(filepath.Join(exeDir, name)) {
				loaded = true
				break
			}
		}
	}
	if loaded {
		log.Println("Loaded .env")
	} else {
		log.Printf("No .env file. Create .env in: %s", exeDir)
	}
	cfg := config.Load()
	if cfg.GoogleID != "" {
		log.Println("Google OAuth: configured")
	} else {
		log.Println("Google OAuth: not configured — add GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET to .env")
	}
	database.SetDBPath(cfg.DatabasePath)
	if err := database.Init(); err != nil {
		log.Fatal("database init:", err)
	}
	defer database.Close()

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Auth: register, login, logout
	mux.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetRegister(w, r)
		} else {
			handlers.PostRegister(w, r)
		}
	})
	mux.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.GetLogin(w, r)
		} else {
			handlers.PostLogin(w, r)
		}
	})
	mux.HandleFunc("/logout", handlers.Logout)

	// OAuth: Google
	if cfg.GoogleID != "" && cfg.GoogleSecret != "" {
		googleOAuth := auth.GoogleConfig(cfg.GoogleID, cfg.GoogleSecret, cfg.BaseURL+"/auth/google/callback")
		mux.HandleFunc("/auth/google", func(w http.ResponseWriter, r *http.Request) {
			url := googleOAuth.AuthCodeURL(uuid.New().String(), oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("prompt", "select_account"))
			http.Redirect(w, r, url, http.StatusFound)
		})
		mux.HandleFunc("/auth/google/callback", func(w http.ResponseWriter, r *http.Request) {
			handleGoogleCallback(w, r, googleOAuth)
		})
	} else {
		mux.HandleFunc("/auth/google", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/login?error=google_not_configured", http.StatusFound)
		})
	}

	// OAuth: GitHub
	if cfg.GitHubID != "" && cfg.GitHubSecret != "" {
		githubOAuth := auth.GitHubConfig(cfg.GitHubID, cfg.GitHubSecret, cfg.BaseURL+"/auth/github/callback")
		mux.HandleFunc("/auth/github", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, githubOAuth.AuthCodeURL(uuid.New().String()), http.StatusFound)
		})
		mux.HandleFunc("/auth/github/callback", func(w http.ResponseWriter, r *http.Request) {
			handleGitHubCallback(w, r, githubOAuth)
		})
	} else {
		mux.HandleFunc("/auth/github", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/login?error=github_not_configured", http.StatusFound)
		})
	}

	// Forum routes
	mux.HandleFunc("/", handlers.Home)
	mux.HandleFunc("/post/new", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handlers.NewPostForm(w, r)
		} else {
			handlers.CreatePost(w, r)
		}
	})
	mux.HandleFunc("/post/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if (strings.HasSuffix(path, "/like") || strings.HasSuffix(path, "/dislike")) && r.Method == http.MethodPost {
			handlers.PostLike(w, r)
			return
		}
		if strings.HasSuffix(path, "/comment") && r.Method == http.MethodPost {
			handlers.AddComment(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handlers.ViewPost(w, r)
			return
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("/comment/", handlers.CommentLike)

	addr := ":" + cfg.ServerPort
	log.Println("Forum server listening on", addr)
	if err := http.ListenAndServe(addr, recoverMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}

// recoverMiddleware catches panics and returns 500 with panic message in body.
func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[panic] %v", err)
				w.WriteHeader(http.StatusInternalServerError)
				w.Write([]byte("Internal Server Error: " + fmt.Sprint(err)))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// handleGoogleCallback exchanges code for token, fetches user, finds or creates DB user, creates session.
func handleGoogleCallback(w http.ResponseWriter, r *http.Request, googleOAuth *oauth2.Config) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Redirect(w, r, "/login?error=no_code", http.StatusFound)
		return
	}
	ctx := context.Background()
	token, err := googleOAuth.Exchange(ctx, code)
	if err != nil {
		http.Redirect(w, r, "/login?error=exchange", http.StatusFound)
		return
	}
	client := googleOAuth.Client(ctx, token)
	gu, err := auth.FetchGoogleUser(ctx, client)
	if err != nil {
		http.Redirect(w, r, "/login?error=user", http.StatusFound)
		return
	}
	u, err := database.UserByProvider("google", gu.ID)
	if err != nil || u == nil {
		username := gu.Name
		if username == "" {
			username = strings.Split(gu.Email, "@")[0]
		}
		userID, err := database.CreateUserOAuth(gu.Email, username, "google", gu.ID)
		if err != nil {
			http.Redirect(w, r, "/login?error=email_taken", http.StatusFound)
			return
		}
		u, _ = database.UserByID(int(userID))
	}
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	sessionID := uuid.New().String()
	if err := database.CreateSession(u.ID, sessionID); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "session", Value: sessionID, Path: "/", MaxAge: 86400,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

func handleGitHubCallback(w http.ResponseWriter, r *http.Request, githubOAuth *oauth2.Config) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Redirect(w, r, "/login?error=no_code", http.StatusFound)
		return
	}
	ctx := context.Background()
	token, err := githubOAuth.Exchange(ctx, code)
	if err != nil {
		http.Redirect(w, r, "/login?error=exchange", http.StatusFound)
		return
	}
	client := githubOAuth.Client(ctx, token)
	gu, err := auth.FetchGitHubUser(ctx, client)
	if err != nil {
		http.Redirect(w, r, "/login?error=user", http.StatusFound)
		return
	}
	providerID := fmt.Sprintf("%d", gu.ID)
	u, err := database.UserByProvider("github", providerID)
	if err != nil || u == nil {
		email := gu.Email
		if email == "" {
			email = gu.Login + "@github.local"
		}
		username := gu.Name
		if username == "" {
			username = gu.Login
		}
		userID, err := database.CreateUserOAuth(email, username, "github", providerID)
		if err != nil {
			http.Redirect(w, r, "/login?error=email_taken", http.StatusFound)
			return
		}
		u, _ = database.UserByID(int(userID))
	}
	if u == nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	sessionID := uuid.New().String()
	if err := database.CreateSession(u.ID, sessionID); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "session", Value: sessionID, Path: "/", MaxAge: 86400,
		HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}
