# Архитектура

Kaikio — монорепо из Go API, React-приложения и статичного лендинга. Всё работает в `docker compose` на Mac и открывается в интернет через Cloudflare Tunnel.

```
 браузер клиента                 браузер мастера (PWA)
 kaikio.com/<slug>               app.kaikio.com
        │                               │
        └──────────── Cloudflare Tunnel ┘
                         │
                 cloudflared (контейнер)
                         │
                  nginx (frontend)
          :80 лендинг + страницы записи
          :81 кабинет мастера (SPA)
                         │  /api/*, /health
                    Go API (app) :8080
                         │
                  PostgreSQL 16 (db)
```

## Части

| Часть | Где | Что делает |
| --- | --- | --- |
| Лендинг | `frontend/landing/` | Статичный HTML на kaikio.com |
| Веб-приложение | `frontend/web/` | React + Vite + TS. Один бандл на два хоста: кабинет мастера на app.kaikio.com и страницы записи `kaikio.com/<slug>`, `kaikio.com/b/<token>`. Service worker (PWA) регистрируется только на app.kaikio.com. Кабинет на экране от 1024px (`useDesktop`, Tailwind `lg:`) показывает меню слева, неделю в календаре и список с карточкой рядом (`Split`) |
| nginx | `frontend/nginx.conf` | Раздаёт статику, решает, какой путь куда, проксирует `/api`. Страницу мастера `/<slug>` берёт у API (`/api/public/pages/{slug}`): это `index.html` приложения с превью ссылки (og-теги) мастера. API берёт `index.html` у nginx (`WEB_INDEX_URL`, на каждый запрос проверяет ETag, так что новая сборка видна сразу); если API недоступен, nginx отдаёт обычный `index.html` |
| API | `backend/` | REST + JSON. JWT для мастеров, публичные эндпоинты для клиентов без входа |
| База | PostgreSQL 16 | Схема в `backend/migrations`, применяется при старте API |

## Бэкенд

- `cmd/server/main.go` — конфиг, подключение к БД, миграции, все роуты (стандартный `net/http` с шаблонами `GET /path/{id}`).
- `internal/handlers` — хендлеры и SQL-запросы (`store.go`), по файлу на область: `auth`, `master` (кабинет), `public` (запись клиента). Области переезжают отсюда на слои [ADR 0011](adr/0011-backend-layers.md) по одной.
- `internal/booking` — первая область на новых слоях: правила брони без HTTP и SQL. Таблица переходов статусов и `Service` (создание, смена статуса, перенос мастером и клиентом, согласие клиента с переносом; всё с записью в `booking_events`) работают через интерфейсы `Repo` и `Slots` (свободно ли время по графику мастера, его реализует `schedule.Service`).
- `internal/catalog` — услуги мастера: проверка (название, цена, длительность, блоки описания, переводы) и `Service` поверх `Repo`.
- `internal/client` — клиенты мастера из таблицы `clients`: список со счётчиками визитов, карточка с историей броней, заметка мастера (до 2000 символов).
- `internal/content` — тексты, которые пишет мастер: блоки описания услуги и «о себе», переводы. Чистые функции для `catalog` и будущего `account`.
- `internal/store/postgres` — реализация `Repo` на Postgres. SQL лежит в `queries/*.sql`, Go-код из него генерирует [sqlc](https://sqlc.dev) в `sqlcdb/` (`make sqlc`, схема берётся из `migrations/`). Сгенерированный код не правят руками; CI проверяет, что он совпадает с запросами.
- `internal/schedule` — рабочее время мастера: неделя, шаблон и сменный цикл, отгулы. Расчёт свободных слотов (рабочие интервалы минус отгулы и занятые брони, с учётом шага, минимального времени до записи и горизонта) — чистые функции в `slots.go`, всё время в часовом поясе мастера. `Service` загружает данные через `Repo` и реализует `booking.Slots`.
- `internal/i18n` — коды ошибок и их тексты на ky/ru/en; язык из `?lang=`, `X-Lang` или `Accept-Language`.
- `internal/auth`, `internal/middleware` — bcrypt, правила пароля, JWT с версией токена, проверка токена.
- `internal/ratelimit` — лимиты попыток входа, регистрации и восстановления (в памяти, [ADR 0007](adr/0007-account-security.md)).
- `internal/mail` — письма через Resend: ссылка восстановления пароля, уведомление о смене email. Без ключа пишет в лог.
- `internal/storage` — файлы (фото работ мастеров) за интерфейсом `Store`; сейчас `Disk` в `PHOTOS_DIR`, потом R2 ([ADR 0008](adr/0008-photo-storage.md)).
- `internal/telegram` — Bot API по HTTP без библиотек: отправка и long polling (`getUpdates`). `handlers/notify.go` решает, кому и что писать, и раз в минуту шлёт напоминания ([ADR 0009](adr/0009-telegram-bot.md)). Без `TELEGRAM_BOT_TOKEN` пишет в лог.
- `internal/db` — подключение и раннер миграций: `pg_try_advisory_lock` против двух запусков сразу, контрольная сумма каждого файла в `schema_migrations` (правка применённой миграции останавливает запуск), файл с первой строкой `-- kaikio:no-transaction` идёт без транзакции (для `CREATE INDEX CONCURRENTLY`). Тесты `internal/db` проверяют, что у каждого внешнего ключа есть индекс и номера миграций не повторяются.
- Логи — `log/slog` (`LOG_FORMAT=text|json`). `middleware.Log` даёт запросу id (CF-Ray или случайный), пишет строку на запрос с маршрутом, а не путём (в путях токены записей), и превращает панику в 500. Ошибка 500 отдаётся только через `httpx.Internal`, который пишет её в лог. По SIGTERM сервер дожидается текущих запросов и сообщений Telegram.

### Куда идём

Старый код ещё держит HTTP, правила и SQL вместе в `internal/handlers`; бронь, услуги, график и клиенты уже перенесены. Целевая схема — модульный монолит: транспорт (`internal/http`) → пакет области (`booking`, `catalog`, …) → хранилище (`store/postgres`, sqlc), подробно в [ADR 0011](adr/0011-backend-layers.md). Код переносится по одной области за PR; новые области сразу пишутся так. Правила базы — [docs/database.md](database.md).

## Ключевые решения

- Пересечения броней запрещены на уровне БД (`EXCLUDE USING gist` на `tstzrange`) — см. [ADR 0002](adr/0002-postgres.md).
- Бронь хранит снимок услуги (название, цена, длительность), чтобы правка услуги не меняла прошлые записи.
- Клиент не регистрируется: управляет записью по ссылке с `cancel_token`.

## Окружения

| Окружение | Где | Адреса |
| --- | --- | --- |
| Прод (ветка `main`, последний тег) | Mac, `~/Desktop/go/kaikio`, `docker-compose.yml` | kaikio.com, app.kaikio.com |
| Staging (ветка `stage`) | Mac, worktree `~/Desktop/go/kaikio-staging`, `docker-compose.staging.yml` (приходит с PR #2) | staging.kaikio.com, app-staging.kaikio.com |
| Локально | `make web-dev` + `go run` | localhost:5173, :8080 |
| CI | GitHub Actions | Postgres в service-контейнере |

Переезд на VPS запланирован перед первыми реальными мастерами ([ADR 0004](adr/0004-hosting.md)).
