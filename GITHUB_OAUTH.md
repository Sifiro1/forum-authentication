# Как создать ключи GitHub для входа на форум

## 1. Откройте настройки разработчика GitHub

Перейдите по ссылке: **https://github.com/settings/developers**

(Или: GitHub → ваш аватар справа вверху → **Settings** → в левом меню внизу **Developer settings**.)

---

## 2. Создайте OAuth‑приложение

- Нажмите **OAuth Apps** (в левом меню).
- Нажмите **New OAuth App** (или **Register a new application**).

---

## 3. Заполните форму

| Поле | Что указать |
|------|-------------|
| **Application name** | Любое название, например: `Forum` или `My Forum` |
| **Homepage URL** | `http://localhost:8080` |
| **Application description** | Можно оставить пустым или написать «Forum login» |
| **Authorization callback URL** | **Обязательно:** `http://localhost:8080/auth/github/callback` |

**Важно:** Callback URL должен быть **точно** таким: `http://localhost:8080/auth/github/callback` (без слэша в конце, порт 8080).

Нажмите **Register application**.

---

## 4. Получите Client ID и Client Secret

После создания приложения откроется страница приложения.

- **Client ID** — виден сразу (длинная строка).
- **Client secret** — нажмите **Generate a new client secret**, придумайте название (например, «Forum») и нажмите **Generate**.  
  Секрет показывается **один раз** — сразу скопируйте его и сохраните.

---

## 5. Добавьте ключи в .env

Откройте файл **`.env`** в папке с форумом и добавьте (или допишите) строки:

```
GITHUB_CLIENT_ID=ваш_client_id_с_github
GITHUB_CLIENT_SECRET=ваш_client_secret_с_github
```

Без пробелов вокруг `=`, без кавычек. Пример:

```
GITHUB_CLIENT_ID=Ov23lixxxxxxxxxx
GITHUB_CLIENT_SECRET=ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Сохраните файл.

---

## 6. Перезапустите форум

Остановите сервер (Ctrl+C) и снова запустите:

```
.\forum.exe
```

В консоли должно появиться, что загружен `.env`. Кнопка **GitHub** на странице входа начнёт работать.

---

## Если что-то пошло не так

- **Ошибка «redirect_uri_mismatch»** — проверьте, что в GitHub в Callback URL указано ровно: `http://localhost:8080/auth/github/callback`.
- **Кнопка не реагирует** — убедитесь, что в `.env` есть и `GITHUB_CLIENT_ID`, и `GITHUB_CLIENT_SECRET`, и что вы перезапустили форум после изменения `.env`.
