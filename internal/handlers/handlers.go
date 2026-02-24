package handlers

import (
	"bytes"
	"fmt"
	"forum-authentication/internal/database"
	"forum-authentication/internal/middleware"
	"forum-authentication/internal/models"
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var mainTemplates *template.Template

// LoadTemplates parses templates from "templates/*.html". Call after os.Chdir to exe dir if needed.
func LoadTemplates() error {
	var err error
	mainTemplates, err = template.New("").ParseGlob("templates/*.html")
	return err
}

func renderPage(w http.ResponseWriter, data map[string]interface{}, pageName string) {
	if mainTemplates == nil {
		log.Printf("[template] mainTemplates is nil (LoadTemplates not called?)")
		http.Error(w, "Internal Server Error: templates not loaded", http.StatusInternalServerError)
		return
	}
	var buf bytes.Buffer
	if err := mainTemplates.ExecuteTemplate(&buf, pageName, data); err != nil {
		log.Printf("[template %s] %v", pageName, err)
		http.Error(w, "Internal Server Error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data["Body"] = template.HTML(buf.String())
	if err := mainTemplates.ExecuteTemplate(w, "layout.html", data); err != nil {
		log.Printf("[template layout.html] %v", err)
		http.Error(w, "Internal Server Error: "+err.Error(), http.StatusInternalServerError)
	}
}

func oauthEnabled() (google, github bool) {
	google = os.Getenv("GOOGLE_CLIENT_ID") != "" && os.Getenv("GOOGLE_CLIENT_SECRET") != ""
	github = os.Getenv("GITHUB_CLIENT_ID") != "" && os.Getenv("GITHUB_CLIENT_SECRET") != ""
	return google, github
}

func Home(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			log.Printf("[Home panic] %v", err)
			http.Error(w, "Internal Server Error: "+fmt.Sprint(err), http.StatusInternalServerError)
		}
	}()
	if r.URL.Path != "/" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	filter := r.URL.Query().Get("filter")
	filterID := 0
	if filter == "category" {
		filterID, _ = strconv.Atoi(r.URL.Query().Get("id"))
	}
	if (filter == "created" || filter == "liked") && userID == 0 {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	posts, err := database.PostsFiltered(filter, filterID, userID)
	if err != nil {
		log.Printf("[Home] PostsFiltered: %v", err)
		http.Error(w, "Internal Server Error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	categories, _ := database.AllCategories()
	if categories == nil {
		categories = []models.Category{}
	}
	if posts == nil {
		posts = []models.Post{}
	}
	googleOK, githubOK := oauthEnabled()

	data := map[string]interface{}{
		"LoggedIn":           userID != 0,
		"Posts":              posts,
		"Categories":         categories,
		"Filter":              filter,
		"FilterID":            filterID,
		"GoogleOAuthEnabled":  googleOK,
		"GitHubOAuthEnabled":  githubOK,
	}
	renderPage(w, data, "index")
}

func ViewPost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/post/")
	id, err := strconv.Atoi(strings.TrimSuffix(path, "/"))
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	userID := middleware.UserIDFromRequest(r)

	post, err := database.PostByID(id, userID)
	if err != nil || post == nil {
		http.NotFound(w, r)
		return
	}
	comments, _ := database.CommentsByPostID(id, userID)
	categories, _ := database.AllCategories()

	data := map[string]interface{}{
		"LoggedIn": userID != 0,
		"Post":     post,
		"Comments": comments,
		"Categories": categories,
	}
	renderPage(w, data, "post")
}

func NewPostForm(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/post/new" || r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}
	if middleware.UserIDFromRequest(r) == 0 {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}
	categories, _ := database.AllCategories()
	renderPage(w, map[string]interface{}{
		"LoggedIn": true, "Categories": categories,
	}, "newpost")
}

func CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/post/new" || r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Redirect(w, r, "/login", http.StatusUnauthorized)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	if title == "" || content == "" {
		http.Error(w, "Title and content are required", http.StatusBadRequest)
		return
	}
	var categoryIDs []int
	for _, s := range r.Form["categories"] {
		id, _ := strconv.Atoi(s)
		if id > 0 {
			categoryIDs = append(categoryIDs, id)
		}
	}

	postID, err := database.CreatePost(userID, title, content, categoryIDs)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/post/"+strconv.Itoa(int(postID)), http.StatusFound)
}

func AddComment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Error(w, "You must be logged in to comment", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/post/")
	path = strings.TrimSuffix(path, "/comment")
	postID, err := strconv.Atoi(path)
	if err != nil || postID <= 0 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		http.Error(w, "Comment cannot be empty", http.StatusBadRequest)
		return
	}

	_, err = database.CreateComment(postID, userID, content)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusFound)
}

func PostLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Error(w, "You must be logged in to like", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/post/")
	path = strings.TrimSuffix(path, "/like")
	path = strings.TrimSuffix(path, "/dislike")
	postID, err := strconv.Atoi(path)
	if err != nil || postID <= 0 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	value := 1
	if strings.HasSuffix(r.URL.Path, "/dislike") {
		value = -1
	}
	if err := database.SetPostLike(userID, postID, value); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	ref := r.Header.Get("Referer")
	if ref == "" {
		ref = "/"
	}
	http.Redirect(w, r, ref, http.StatusFound)
}

func CommentLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	userID := middleware.UserIDFromRequest(r)
	if userID == 0 {
		http.Error(w, "You must be logged in to like", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/comment/")
	path = strings.TrimSuffix(path, "/like")
	path = strings.TrimSuffix(path, "/dislike")
	commentID, err := strconv.Atoi(path)
	if err != nil || commentID <= 0 {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	value := 1
	if strings.HasSuffix(r.URL.Path, "/dislike") {
		value = -1
	}
	if err := database.SetCommentLike(userID, commentID, value); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	ref := r.Header.Get("Referer")
	if ref == "" {
		ref = "/"
	}
	http.Redirect(w, r, ref, http.StatusFound)
}
