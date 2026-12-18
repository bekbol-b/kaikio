# Kaikio

Онлайн-запись к мастерам в Бишкеке (барберы, бьюти-мастера). Мастер получает страницу записи `kaikio.com/<slug>`, клиент выбирает услугу и время без переписки. Интерфейс и ошибки API на трёх языках: ky, ru, en.

Подробнее: [docs/architecture.md](docs/architecture.md) (как устроено), [docs/domain.md](docs/domain.md) (термины и правила записи), [docs/workflow.md](docs/workflow.md) (задачи, ветки, PR), [docs/database.md](docs/database.md) (схема и правила базы), [docs/adr/](docs/adr/) (почему решено именно так).

## Структура

- `backend/` — Go API. `cmd/server/main.go` регистрирует все роуты; `internal/handlers` — HTTP и SQL; `internal/schedule` — расчёт свободных слотов (чистые функции, без БД); `internal/i18n` — тексты ошибок; `migrations/` — SQL-миграции.
- `frontend/web/` — React + Vite + TypeScript: кабинет мастера (app.kaikio.com) и страница записи клиента (kaikio.com/<slug>). Тексты в `src/locales/{ky,ru,en}.ts`.
- `frontend/landing/` — статичный лендинг. `frontend/nginx.conf` раздаёт всё и проксирует `/api`.
- `e2e/` — Playwright smoke-тесты.
- `docker-compose.yml` — прод на Mac Бекбола через Cloudflare Tunnel.

## Команды

```bash
make help        # все команды
make lint        # gofmt, go vet, golangci-lint, oxlint, tsc
make test-db     # одноразовый Postgres на :5433 (нужен Docker)
make test        # Go unit + интеграционные тесты на Postgres, сборка фронта
make test-unit   # только Go unit-тесты, без БД
make sqlc        # Go-код из backend/internal/store/postgres/queries/*.sql (после правки запросов или миграций)
make web-dev     # фронт на :5173, /api -> :8080
make e2e         # Playwright; нужны API на :8080 и `vite preview` на :4173
```

Интеграционные тесты запускаются, только если задан `KAIKIO_TEST_DATABASE_URL`, и **стирают схему public** этой базы. Никогда не указывай на неё рабочую базу.

Перед PR: `make lint` и `make test` зелёные. `golangci-lint` той же версии, что в CI: `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`, sqlc: `go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1`. CI (`.github/workflows/ci.yml`) гоняет то же самое плюс e2e.

## Правила

- Одна задача (issue) = одна ветка от `stage` = один PR в `stage`. Ветки `feat/…`, `fix/…`, `docs/…`, `chore/…`. Коммиты по Conventional Commits: `feat(api): …`. `stage` идёт на staging, `main` — это прод; в `main` попадает только PR выпуска `stage` → `main` и срочные фиксы (подробно в [docs/workflow.md](docs/workflow.md)).
- Каждый PR с видимыми изменениями добавляет строку в `CHANGELOG.md`, раздел `Unreleased`.
- Схема БД меняется только новой миграцией `NNNN_name.sql`. Применённые миграции не редактировать. Новые таблицы и колонки — по правилам [docs/database.md](docs/database.md) (имена, индекс на каждый FK, каскад только для деталей, секреты хешем).
- Новый код бэкенда — по слоям [ADR 0011](docs/adr/0011-backend-layers.md): в хендлере нет SQL и бизнес-правил, правила в пакете области, SQL в хранилище. Статусы брони меняются только через таблицу переходов. Ошибку 500 всегда писать в лог.
- Время хранится в `timestamptz`; часовой пояс мастера в `masters.timezone` (по умолчанию `Asia/Bishkek`). Деньги — целые сомы (`INT`).
- Защиту от двойной записи держит exclusion constraint `bookings_no_overlap`. Не заменяй его проверкой в коде, проверка в коде нужна только для понятной ошибки.
- Любой новый текст для пользователя добавляется сразу на ky, ru и en (бэкенд: `internal/i18n`, фронт: `src/locales`). Ошибки API: `{"error": "<код>", "message": "<текст>"}` через `httpx.Error`; ответ 500 — только `httpx.Internal(w, r, err)`, он пишет ошибку в лог. Путь запроса в лог не писать: в нём токены записей.
- Логику расчёта времени держи в `internal/schedule` и покрывай табличными тестами.
- Новый эндпоинт: роут в `main.go`, описание в `README.md` (раздел «Эндпоинты»), тест.
- Решение, которое дорого отменить (новая зависимость, смена подхода), оформляется ADR в `docs/adr/`.

## Нельзя

- Коммитить `.env`, токены, ключи. Секреты только в `.env` на сервере.
- Пушить напрямую в `stage` или `main`, открывать PR задачи сразу в `main`, переписывать историю чужих веток.
- Трогать прод (`docker compose` на Mac, туннель, DNS) без явной просьбы Бекбола.
- Добавлять зависимости без причины; ORM не используем.
- Отключать или пропускать тесты, чтобы CI стал зелёным.
