# Forum Authentication

**Основа проекта — [Forum](https://github.com/Sifiro1/forum)** (папка `forum/` в этом репозитории).  
**forum-authentication** — это **модификация** форума: добавлена аутентификация через **Google** и **GitHub** OAuth при сохранении входа по email/паролю.

- **Основа:** папка `forum/` или [Sifiro1/forum](https://github.com/Sifiro1/forum) — оригинальный форум (посты, комментарии, категории, лайки).
- **Модификация:** код в корне репозитория (`main.go`, `internal/`, `templates/`) — форум + OAuth Google/GitHub.
- **Запуск:** из корня репозитория: `go run .` или `CGO_ENABLED=0 go build -o forum.exe .` и затем `.\forum.exe`.
- **Интеграция:** как добавить эту аутентификацию в другой проект Forum — см. **[INTEGRATION.md](INTEGRATION.md)**.

## Requirements

- Go 1.21+
- (Optional) Google and GitHub OAuth app credentials for social login

## Allowed packages

- Standard Go library
- SQLite: `modernc.org/sqlite` (pure Go; no CGO). You may use `github.com/mattn/go-sqlite3` if you have CGO.
- `golang.org/x/crypto/bcrypt`
- `github.com/google/uuid`
- `golang.org/x/oauth2` (for Google and GitHub OAuth)

## Quick start

1. Clone and go to the project directory:

```bash
cd forum-authentication
```

2. Install dependencies and run:

```bash
go mod tidy
go run .
```

The server listens on `http://localhost:8080` by default.

3. **Email/password**: Use **Register** to create an account (email + password). Then **Login** with the same credentials.

4. **Google / GitHub login**: Configure OAuth (see below), then use the "Google" or "GitHub" buttons on the login/register pages.

## OAuth setup

### Google

1. Go to [Google Cloud Console](https://console.cloud.google.com/) → APIs & Services → Credentials.
2. Create an **OAuth 2.0 Client ID** (Web application).
3. Add authorized redirect URI: `http://localhost:8080/auth/google/callback` (or your `BASE_URL` + `/auth/google/callback`).
4. Set environment variables:

```bash
set GOOGLE_CLIENT_ID=your_client_id
set GOOGLE_CLIENT_SECRET=your_client_secret
```

### GitHub

Пошаговая инструкция на русском: **[GITHUB_OAUTH.md](GITHUB_OAUTH.md)**.

Кратко:
1. [GitHub → Settings → Developer settings → OAuth Apps](https://github.com/settings/developers) → **New OAuth App**.
2. **Authorization callback URL:** `http://localhost:8080/auth/github/callback`.
3. Скопируйте **Client ID** и **Client secret** (секрет показывается один раз).
4. Добавьте в `.env`: `GITHUB_CLIENT_ID=...` и `GITHUB_CLIENT_SECRET=...`, перезапустите форум.

### Optional env vars

| Variable          | Default           | Description                    |
|-------------------|-------------------|--------------------------------|
| `PORT`            | `8080`            | Server port                    |
| `DB_PATH`         | `forum.db`        | SQLite database file path     |
| `SESSION_SECRET`  | (dev default)     | Secret for signing cookies    |
| `BASE_URL`        | `http://localhost:8080` | Base URL for OAuth callbacks |

## Project layout

```
forum-authentication/
├── forum/                 # Основа — оригинальный Forum (Sifiro1/forum)
│   ├── main.go
│   ├── internal/, templates/, static/
│   └── README.md
├── main.go                # Точка входа (форум + модификация OAuth)
├── go.mod
├── templates/             # Шаблоны (форум + кнопки Google/GitHub)
├── static/
├── internal/
│   ├── config/           # Конфиг, переменные окружения
│   ├── auth/             # OAuth Google/GitHub
│   ├── database/         # БД (расширена под OAuth)
│   ├── handlers/, middleware/, models/
│   └── session/
├── INTEGRATION.md         # Как добавить эту аутентификацию в другой Forum
├── Audit.txt, Explain.txt
└── README.md
```

## Features

- **Forum**: posts with title, content, categories; comments; like/dislike on posts and comments; filters (all, by category, my posts, liked).
- **Registration**: email + username + password; duplicate email/username returns an error.
- **Login**: email + password, or **Google** / **GitHub** OAuth.
- **Sessions**: stored in DB, session ID in cookie.
- **Protected routes**: create post, comment, like require login.

## Build

```bash
go build -o forum .
./forum   # or forum.exe on Windows
```

## Audit (Audit.txt)

The project is designed to satisfy the audit:

- Login with GitHub and Google works; user can enter the forum.
- Login with Google/GitHub, create a post, logout — the post remains visible.
- User created via OAuth or registration can log in again and has full rights.
- Creating an account twice with the same email shows an error.
- Login with missing or wrong email/password shows an error message.
- Registration asks for email and password.
- More than two authentication methods: Google and GitHub (plus email/password).
- Code follows Go practices; no unnecessary requests or recursion.

For a detailed explanation of the task and solution, see **Explain.txt**.
