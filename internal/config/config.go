package config

import (
	"bufio"
	"bytes"
	"os"
	"strings"
)

// LoadEnv reads a .env file and sets environment variables (KEY=VALUE per line).
// path — full path to .env (e.g. "C:\...\forum-authentication\.env").
func LoadEnv(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first {
			line = strings.TrimPrefix(line, "\xef\xbb\xbf") // UTF-8 BOM
			first = false
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		i := strings.Index(line, "=")
		if i <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		if key == "" {
			continue
		}
		val = strings.Trim(val, `"'`)
		// Remove trailing CR if present
		val = string(bytes.TrimSuffix([]byte(val), []byte("\r")))
		os.Setenv(key, val)
	}
	return true
}

// Config holds application configuration.
type Config struct {
	ServerPort    string
	DatabasePath  string
	SessionSecret string
	GoogleID      string
	GoogleSecret  string
	GitHubID      string
	GitHubSecret  string
	BaseURL       string
}

// Load reads configuration from environment with defaults.
func Load() *Config {
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	return &Config{
		ServerPort:    getEnv("PORT", "8080"),
		DatabasePath:  getEnv("DB_PATH", "forum.db"),
		SessionSecret: getEnv("SESSION_SECRET", "change-me-in-production-secret-key"),
		GoogleID:      os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleSecret:  os.Getenv("GOOGLE_CLIENT_SECRET"),
		GitHubID:      os.Getenv("GITHUB_CLIENT_ID"),
		GitHubSecret:  os.Getenv("GITHUB_CLIENT_SECRET"),
		BaseURL:       baseURL,
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
