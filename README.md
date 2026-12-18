# Kaikio

Онлайн-запись к мастерам (барберы, бьюти-мастера). Монорепо:

- `backend/` — Go API (JWT + bcrypt, PostgreSQL, миграции в `backend/migrations`)
- `frontend/landing/` — статичные лендинги: для клиентов (kaikio.com) и для мастеров, Kaikio Pro (kaikio.com/pro)
- `frontend/web/` — React + Vite + TypeScript: кабинет мастера (app.kaikio.com) и страница записи клиента (kaikio.com/<slug>)
- `frontend/nginx.conf` — раздаёт лендинг и собранное приложение, проксирует `/api/*` в бэкенд
- `docker-compose.yml` — db, app, frontend и cloudflared (туннель Cloudflare)
- `docker-compose.staging.yml` — staging рядом с продом, со своей базой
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

## Staging

Тот же код на staging.kaikio.com (клиенты) и app-staging.kaikio.com (кабинет), со своей базой и своим `JWT_SECRET`. Прод не трогает.

```bash
cp .env.staging.example .env.staging   # один раз, задать JWT_SECRET
docker compose -f docker-compose.staging.yml --env-file .env.staging up -d --build
```

- Лендинг: `http://localhost:3100`, приложение: `http://localhost:3101`
- В туннеле Cloudflare (Public Hostnames): `staging.kaikio.com → http://host.docker.internal:3100`, `app-staging.kaikio.com → http://host.docker.internal:3101`
- Остановить: `docker compose -f docker-compose.staging.yml down` (база сохранится в volume `kaikio-staging_pgdata`)

## Эндпоинты

Ошибки приходят как `{"error": "<код>", "message": "<текст>"}`, текст на языке из `?lang=`, `X-Lang` или `Accept-Language` (ky, ru, en).

- `GET /health`
- `POST /api/register`, `POST /api/login`, `GET /api/me`, `POST /api/me/password`, `POST /api/me/email` (отправляет ссылку на новый адрес), `POST /api/email/confirm`
- Восстановление пароля: `POST /api/password/forgot` (всегда 204), `POST /api/password/reset`
- Лимиты попыток: вход по IP и по неудачным попыткам на email, восстановление по IP и email, регистрация по IP; при превышении 429 с `Retry-After`
- Кабинет мастера (нужен `Authorization: Bearer <token>`):
  `GET|PUT /api/master` (`about`: блоки `experience`, `education`, `materials`; `translations`: `{"ky": {"bio", "about"}}`), `GET|POST /api/master/services`, `PUT|DELETE /api/master/services/{id}` (`details`: блоки `includes`, `for_whom`, `lasts`, `prepare`, `aftercare`, до 500 символов каждый; `translations`: `{"en": {"name", "description", "details"}}`; без поля сохранённые блоки и переводы не меняются),
  `GET /api/master/schedule`, `PUT /api/master/schedule/hours` (часы недели, `template`: `5/2`, `6/1`, `2/2`, `evening`, `custom`, и `cycle` `{on, off, start}` для сменного графика), `POST /api/master/time-off`, `DELETE /api/master/time-off/{id}`,
  `GET /api/master/bookings?from=YYYY-MM-DD&to=YYYY-MM-DD`, `POST /api/master/bookings` (запись вручную), `PATCH /api/master/bookings/{id}` (статус; при `cancelled_master` можно `message`), `POST /api/master/bookings/{id}/move` (`starts_at`, `message`),
  `GET /api/master/clients`, `GET /api/master/clients/{phone}`, `PUT /api/master/clients/{phone}/note`,
  чат по записи: `GET /api/master/chats` (переписки, `unread`), `GET|POST /api/master/bookings/{id}/messages` (`body` до 1000 символов; чтение отмечает сообщения клиента прочитанными),
  `GET /api/master/photos`, `POST /api/master/photos` (multipart, поле `photo`, JPEG или PNG до 8 МБ, до 20 фото), `PUT /api/master/photos/order` (`{"ids": [...]}`, все фото в новом порядке), `DELETE /api/master/photos/{id}`,
  `GET /api/master/reviews?before=<id>` (средняя, отзывы по 20, `more`), `PATCH /api/master/reviews/{id}` (`reply`, пустой убирает ответ; `hidden_reason`: `rude`, `personal`, `off_topic`, пустой показывает текст),
  `GET /api/master/telegram` (`bot`, `connected`), `POST /api/master/telegram/link` (одноразовая ссылка `t.me/<бот>?start=m_<код>`; 503 без бота), `DELETE /api/master/telegram`
- Публичная запись:
  `GET /api/public/pages/{slug}` (HTML страницы мастера с превью ссылки, nginx отдаёт его на `kaikio.com/<slug>`), `GET /api/public/masters/{slug}` (с `photos`, `rating` и тремя последними `reviews`), `GET /api/public/masters/{slug}/reviews?before=<id>`, `GET /api/public/photos/{key}` (файл фото), `GET /api/public/masters/{slug}/slots?service_id=&date=&days=`,
  `POST /api/public/masters/{slug}/bookings`, `GET /api/public/bookings/{token}`, `POST /api/public/bookings/{token}/cancel`,
  `POST /api/public/bookings/{token}/accept` (клиент согласен с переносом), `POST /api/public/bookings/{token}/reschedule` (`starts_at`, свободный слот), `GET|POST /api/public/bookings/{token}/messages` (чат с мастером),
  `POST /api/public/bookings/{token}/review` (`rating` 1–5, `text`; в `GET` брони есть `review` и `can_review`); в брони также `telegram_bot` (имя бота или пусто) и `telegram` (напоминания идут в чат)
- Аккаунт клиента (вход через Telegram-бота, сессия в заголовке `X-Client-Token`):
  `POST /api/client/login` (`code`, `secret`, `url` на бота; 503 без бота), `POST /api/client/login/check` (`code`, `secret`; 202 пока номер не прислан, 200 с `token` один раз, 410 если устарело),
  `GET /api/client/me` (`phone`, `name`), `GET /api/client/bookings` (записи с этим номером у всех мастеров), `POST /api/client/logout`.
  Если клиент записывается со своим номером, пока вошёл, напоминания в Telegram включаются сами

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
