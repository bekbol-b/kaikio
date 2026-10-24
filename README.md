# Kaikio

Онлайн-запись к мастерам (барберы, бьюти-мастера). Монорепо:

- `backend/` — Go API (JWT + bcrypt, PostgreSQL, миграции в `backend/migrations`)
- `frontend/` — nginx со статикой: `landing/` (kaikio.com) и `app/` (app.kaikio.com), проксирует `/api/*` в бэкенд
- `docker-compose.yml` — db, app, frontend и cloudflared (туннель Cloudflare)

## Запуск

```bash
cp .env.example .env   # заполнить JWT_SECRET, POSTGRES_PASSWORD, TUNNEL_TOKEN
docker compose up -d --build
```

- API: `http://localhost:8080`
- Лендинг: `http://localhost:3000`, приложение: `http://localhost:3001`
- Postgres: порт `5432`

`.env` содержит секреты и в git не попадает (см. `.gitignore`).

## Эндпоинты

- `GET /health` — проверка живости
- `POST /api/register` — `{"email":"...","password":"..."}` → `{"token": "...", "user": {...}}`
- `POST /api/login` — `{"email":"...","password":"..."}` → `{"token": "...", "user": {...}}`
- `GET /api/me` — `Authorization: Bearer <token>` → текущий пользователь

## Локальная разработка бэкенда без Docker

```bash
cd backend
env $(cat ../.env | xargs) POSTGRES_HOST=localhost go run ./cmd/server
```
