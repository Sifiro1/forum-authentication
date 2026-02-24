# Как добавить forum-authentication в основной проект Forum

**Основа:** проект **Forum** (папка `forum/` в этом репозитории или [Sifiro1/forum](https://github.com/Sifiro1/forum)).  
**forum-authentication** — **модификация** форума: добавляет вход через Google, GitHub и сохранённый вход по email/паролю.

---

## Вариант 1: Запуск модифицированного форума (из этого репозитория)

В корне **forum-authentication** уже собран форум с аутентификацией (основа — forum, модификация — OAuth):

- главная с постами, комментариями, категориями, лайками,
- регистрация и вход (email + username + пароль, а также Google и GitHub),
- создание постов, комментариев для авторизованных пользователей.

**Запуск:** из корня репозитория (не из папки `forum/`): `go run .` или `.\forum.exe`. Папка `forum/` — оригинальная основа для справки.

---

## Вариант 2: У вас есть отдельный проект Forum и вы хотите добавить в него аутентификацию

Если основной код форума лежит в другом репозитории (например, `forum` или `forum-project`), аутентификацию можно перенести туда так.

### Шаг 1: Структура основного проекта

Предполагается, что у вас примерно такая структура:

```
forum/                    # ваш основной проект
├── main.go
├── go.mod                # модуль например forum
├── internal/
│   ├── handlers/
│   ├── database/         # или pkg/db
│   └── ...
└── templates/
```

### Шаг 2: Что скопировать из forum-authentication

Скопируйте в проект **forum** следующие каталоги и файлы:

| Откуда (forum-authentication) | Куда (forum) |
|-------------------------------|--------------|
| `internal/config/`            | `internal/config/` |
| `internal/auth/`              | `internal/auth/`   |
| `internal/session/`          | `internal/session/` |
| `internal/models/user.go`     | в ваши модели (или `internal/models/`) |
| `templates/login.html`       | `templates/login.html` |
| `templates/register.html`    | `templates/register.html` |
| `.env.example`               | в корень forum (по желанию) |

В **forum** уже должны быть:

- таблица пользователей (или её нужно добавить по образцу из `forum-authentication/internal/database/` — users, sessions);
- возможность получать текущего пользователя в обработчиках (как в `handlers/context.go` и middleware).

### Шаг 3: Зависимости в go.mod (forum)

В `go.mod` основного проекта **forum** должны быть те же зависимости, что и у forum-authentication:

```bash
cd forum
go get golang.org/x/crypto/bcrypt
go get golang.org/x/oauth2
go get github.com/google/uuid
go get modernc.org/sqlite
# или go get github.com/mattn/go-sqlite3
```

Импорты в скопированных пакетах нужно поправить: заменить `forum-authentication` на имя вашего модуля (например `forum`) в `go.mod`.

Пример: если в forum у вас `module forum`, то в скопированных файлах замените:

- `forum-authentication/internal/...` → `forum/internal/...`

### Шаг 4: База данных в forum

В вашей БД должны быть таблицы (или миграции по аналогии с forum-authentication):

- **users** — id, email, password_hash, name, avatar_url, provider, provider_id, created_at;
- **sessions** — id, user_id, expires_at.

Если в forum уже есть своя таблица пользователей — добавьте в неё поля `provider` и `provider_id` (для Google/GitHub) и при необходимости таблицу `sessions`. Логику создания/поиска пользователя и сессий можно взять из `internal/database/user.go` и `internal/session/session.go`.

### Шаг 5: Маршруты и обработчики в forum

В **forum** нужно:

1. Инициализировать конфиг (как в `internal/config`), OAuth-конфиги Google/GitHub, хранилище сессий.
2. Добавить маршруты:
   - `GET /login`, `POST /login`
   - `GET /register`, `POST /register`
   - `GET /logout`
   - `GET /auth/google`, `GET /auth/google/callback`
   - `GET /auth/github`, `GET /auth/github/callback`
3. Обернуть нужные маршруты middleware:
   - загрузка текущего пользователя из сессии (аналог `WithUser`);
   - проверка авторизации для защищённых страниц (аналог `RequireAuth`).

Логику можно скопировать из `forum-authentication/internal/handlers/` (handlers.go, oauth.go, middleware.go, routes.go) и адаптировать под ваши обработчики и шаблоны (например, встроить логин/регистрацию в ваш `base.html`).

### Шаг 6: Переменные окружения

В forum используйте те же переменные, что и в forum-authentication:

- `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`
- `GITHUB_CLIENT_ID`, `GITHUB_CLIENT_SECRET`
- `SESSION_SECRET`, `BASE_URL` (и при необходимости `PORT`, `DB_PATH`)

Описание — в README.md и `.env.example` в forum-authentication.

### Шаг 7: Шаблоны

В вашем форуме в шаблонах навигации добавьте ссылки:

- Вход: `/login`
- Регистрация: `/register`
- Выход: `/logout`

Содержимое страниц логина и регистрации можно взять из `templates/login.html` и `templates/register.html` в forum-authentication и встроить в ваш общий layout.

---

## Итог

- **Если вы сдаёте только «forum-authentication»** — этот репозиторий уже полный форум с аутентификацией, ничего подключать не нужно.
- **Если у вас есть отдельный проект Forum** — копируйте пакеты и шаблоны из forum-authentication в проект forum, поправьте модуль и маршруты, добавьте таблицы и переменные окружения по этой инструкции.

При необходимости можно держать forum и forum-authentication в одном монорепо (например, папки `forum/` и `forum-authentication/` рядом) и копировать код вручную или вынести общую часть в отдельный пакет.
