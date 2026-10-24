# Kaikio

Онлайн-запись к мастерам (барберы, бьюти-мастера). Монорепо:

- `backend/` — Go API (JWT + bcrypt, PostgreSQL, миграции в `backend/migrations`)
- `frontend/landing/` — статичный лендинг kaikio.com
- `frontend/web/` — React + Vite + TypeScript: кабинет мастера (app.kaikio.com) и страница записи клиента (kaikio.com/<slug>)
- `frontend/nginx.conf` — раздаёт лендинг и собранное приложение, проксирует `/api/*` в бэкенд
- `docker-compose.yml` — db, app, frontend и cloudflared (туннель Cloudflare)
- `e2e/` — Playwright smoke-тесты

Как устроено и как ведём работу: [docs/architecture.md](docs/architecture.md), [docs/domain.md](docs/domain.md), [docs/workflow.md](docs/workflow.md), решения в [docs/adr/](docs/adr/), изменения в [CHANGELOG.md](CHANGELOG.md). Правила для агентов — [CLAUDE.md](CLAUDE.md). Все команды: `make help`.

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

Ошибки приходят как `{"error": "<код>", "message": "<текст>"}`, текст на языке из `?lang=`, `X-Lang` или `Accept-Language` (ky, ru, en).

- `GET /health`
- `POST /api/register`, `POST /api/login`, `GET /api/me`
- Кабинет мастера (нужен `Authorization: Bearer <token>`):
  `GET|PUT /api/master`, `GET|POST /api/master/services`, `PUT|DELETE /api/master/services/{id}`,
  `GET /api/master/schedule`, `PUT /api/master/schedule/hours`, `POST /api/master/time-off`, `DELETE /api/master/time-off/{id}`,
  `GET /api/master/bookings?from=YYYY-MM-DD&to=YYYY-MM-DD`, `PATCH /api/master/bookings/{id}`
- Публичная запись:
  `GET /api/public/masters/{slug}`, `GET /api/public/masters/{slug}/slots?service_id=&date=&days=`,
  `POST /api/public/masters/{slug}/bookings`, `GET /api/public/bookings/{token}`, `POST /api/public/bookings/{token}/cancel`

## Локальная разработка бэкенда без Docker

```bash
cd backend
env $(cat ../.env | xargs) POSTGRES_HOST=localhost go run ./cmd/server
```

## Фронтенд локально

```bash
cd frontend/web
npm install
npm run dev   # http://localhost:5173, /api проксируется на localhost:8080
```

Страница записи в dev-режиме открывается как `http://localhost:5173/<slug>`.
