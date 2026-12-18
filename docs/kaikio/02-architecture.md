# Архитектура

Документ описывает, из каких частей состоит Kaikio, как они связаны и какие механизмы общие для всех функций. Таблицы базы описаны в [03-data/schema.md](03-data/schema.md). Где какой файл лежит, сказано в [05-implementation-map.md](05-implementation-map.md).

## 1. Части системы и среда выполнения

**Факт.** Kaikio — монорепозиторий из трёх частей:

| Часть | Каталог | Технологии |
|---|---|---|
| API | `backend/` | Go 1.26 (`backend/go.mod`), стандартный `net/http`, pgx/v5, sqlc, `log/slog` |
| Веб-приложение | `frontend/web/` | React 19, Vite 8, TypeScript, TanStack Query 5, react-router 8, i18next, Tailwind 4, vite-plugin-pwa (`frontend/web/package.json`) |
| Лендинги | `frontend/landing/` | статичный HTML, CSS и JS без сборки |

**Факт.** В проде и на staging всё запускается через `docker compose` на одном Mac. Снаружи трафик приходит через Cloudflare Tunnel (`docker-compose.yml`, сервис `cloudflared`). Подробно про окружения и запуск: [08-operations.md](08-operations.md).

```mermaid
flowchart LR
  subgraph Internet
    C[Браузер клиента<br/>kaikio.com]
    M[Браузер мастера, PWA<br/>app.kaikio.com]
  end
  CF[Cloudflare Tunnel<br/>контейнер cloudflared]
  subgraph frontend[контейнер frontend, nginx]
    N80[":80 лендинги,<br/>страницы записи"]
    N81[":81 кабинет, SPA"]
  end
  API[контейнер app<br/>Go API :8080]
  DB[(контейнер db<br/>PostgreSQL 16)]
  VOL[(том photos<br/>файлы фото)]
  TG[Telegram Bot API]
  RS[Resend API]
  C --> CF
  M --> CF
  CF --> N80
  CF --> N81
  N80 -- "/api/*, /health" --> API
  N81 -- "/api/*, /health" --> API
  API -- "WEB_INDEX_URL:<br/>index.html для превью" --> N81
  API --> DB
  API --> VOL
  API -- "long polling,<br/>sendMessage" --> TG
  API -- "письма" --> RS
```

**Факт.** Процесс API один. Внутри него работают:

| Что | Где запускается | Жизненный цикл |
|---|---|---|
| HTTP-сервер | `cmd/server/main.go`, `srv.ListenAndServe` | до сигнала `SIGTERM` или `Ctrl+C` |
| Опрос Telegram (`getUpdates`) | `go bot.Poll(stop, notify.HandleUpdate)` | только если задан `TELEGRAM_BOT_TOKEN` и бот ответил при старте |
| Напоминания | `go notify.Reminders(stop)` | всегда, тикер раз в минуту |
| Отправка уведомлений | горутина на каждое событие в `Notifier.Notify` и `NotifyMessage` | до 20 секунд на отправку |
| Отправка писем | горутина в `AuthHandler.sendLater` | до 30 секунд на письмо |

**Вывод.** Фоновые задачи живут в том же процессе, что и HTTP. Второй экземпляр API начнёт второй опрос Telegram и второй цикл напоминаний. Чем это ограничивает масштабирование, разобрано в [06-scaling.md](06-scaling.md).

## 2. Порядок старта и остановки

**Факт** (`cmd/server/main.go`):

1. `config.Load()` читает переменные окружения. Список и значения по умолчанию: [08-operations.md](08-operations.md), раздел «Конфигурация».
2. `setupLogger` делает `slog` логгером по умолчанию, текстовым или JSON.
3. Подключение к базе (`db.Connect`) и миграции (`db.RunMigrations`) делят один контекст на 30 секунд. Работа раннера миграций описана в [03-data/schema.md](03-data/schema.md), раздел «Миграции».
4. Выбор отправителя писем: `mail.Resend`, если задан `RESEND_API_KEY`, иначе `mail.Log`.
5. Запуск бота Telegram: `StartUsername` (до 5 попыток, общий лимит 30 секунд), затем опрос в горутине. Если бот не ответил, API работает без него, а сообщения уходят в лог.
6. Сборка обработчиков и сервисов, регистрация маршрутов в `http.ServeMux`.
7. Таймауты сервера: `ReadHeaderTimeout` 10 с, `ReadTimeout`, `WriteTimeout`, `IdleTimeout` по 2 мин.
8. По сигналу: `srv.Shutdown` с лимитом 20 секунд, затем `notify.Wait()`.

**Вывод.** Если миграции не уложатся в 30 секунд вместе с подключением, API не стартует. Для больших миграций это ограничение (см. [03-data/schema.md](03-data/schema.md)).

**Факт.** `notify.Wait()` ждёт только горутины `Notify`. Горутины `NotifyMessage` и `sendLater` в группу ожидания не добавлены (`handlers/notify.go`, `handlers/auth.go`). Последствия описаны в [09-security-reliability.md](09-security-reliability.md).

## 3. Слои бэкенда

### 3.1. Целевая схема

**Факт.** [ADR 0011](../adr/0011-backend-layers.md) задаёт модульный монолит из трёх слоёв:

- транспорт (`internal/http`) разбирает запрос и переводит ошибки в коды;
- пакет области (`booking`, `catalog`, `schedule`, `client` и другие) держит правила и объявляет интерфейс `Repo`;
- хранилище (`internal/store/postgres`) реализует `Repo` на SQL, сгенерированном sqlc.

**Факт.** Правила `depguard` в `backend/.golangci.yml` запрещают пакетам областей импортировать `net/http`, `pgx`, `internal/http` и `internal/store`. Пакету `internal/http` запрещено импортировать `pgx` и `internal/store`. Правила применяются к путям из списка, в том числе к ещё не созданным (`account`, `review`, `chat`, `media`, `notify`).

**Факт.** Каталога `backend/internal/http` в репозитории нет. Транспорт новых областей пока живёт в `internal/handlers`, и правило `transport` к нему не применяется.

### 3.2. Текущее состояние по областям

| Область | Правила | Хранилище | HTTP | Состояние |
|---|---|---|---|---|
| Записи | `internal/booking` (`booking.go`, `service.go`) | `store/postgres/booking.go`, `queries/booking.sql` | `handlers/public.go`, `handlers/master.go`, `handlers/clients.go` | перенесена, но чтение списков и страницы записи ещё в SQL обработчиков |
| Услуги | `internal/catalog`, `internal/content` | `store/postgres/catalog.go` | `handlers/master.go`, `handlers/public.go`, `handlers/page.go` | перенесена |
| График | `internal/schedule` | `store/postgres/schedule.go` | `handlers/master.go`, `handlers/public.go` | перенесена |
| Клиенты | `internal/client` | `store/postgres/client.go` | `handlers/clients.go` | перенесена, заметка пишется в две таблицы |
| Аккаунт мастера | нет | SQL в `handlers/auth.go` | `handlers/auth.go` | старый код |
| Профиль мастера | нет | SQL в `handlers/master.go`, `handlers/store.go` | `handlers/master.go` | старый код |
| Отзывы | нет | SQL в `handlers/reviews.go` | `handlers/reviews.go` | старый код |
| Фото | нет, файлы через `internal/storage` | SQL в `handlers/photos.go` | `handlers/photos.go` | старый код |
| Чат | нет | SQL в `handlers/chat.go` | `handlers/chat.go` | старый код |
| Telegram и напоминания | нет, транспорт `internal/telegram` | SQL в `handlers/notify.go` | `handlers/notify.go` | старый код |
| Кабинет клиента | нет | SQL в `handlers/client_account.go` | `handlers/client_account.go` | старый код |
| Превью страницы | нет | `masterBySlug` в `handlers/store.go` | `handlers/page.go` | старый код |

**Вывод.** Половина кода по объёму ещё в `internal/handlers` (около 3,5 тыс. строк без тестов). Там HTTP, правила и SQL смешаны. Здесь одно и то же правило может жить в двух местах, например нормализация телефона (`handlers/store.go`) и проверка блоков (`content`).

### 3.3. Зависимости пакетов

Граф собран командой `go list -f '{{.Imports}}'` по каждому пакету. Показаны только внутренние пакеты и внешние системы.

```mermaid
flowchart TD
  main[cmd/server] --> handlers
  main --> middleware
  main --> db
  main --> config
  main --> mail
  main --> telegram
  main --> storage
  main --> pg[store/postgres]
  main --> booking
  main --> catalog
  main --> schedule
  main --> client

  handlers --> auth
  handlers --> booking
  handlers --> catalog
  handlers --> client
  handlers --> schedule
  handlers --> content
  handlers --> httpx
  handlers --> i18n
  handlers --> mail
  handlers --> middleware
  handlers --> ratelimit
  handlers --> storage
  handlers --> telegram
  handlers --> models
  handlers -. "SQL через pgx" .-> PG[(PostgreSQL)]

  middleware --> auth
  middleware --> httpx
  middleware -. "token_version" .-> PG
  httpx --> i18n

  booking --> models
  catalog --> content
  catalog --> models
  content --> i18n
  content --> models
  schedule --> models
  client --> models

  pg --> booking
  pg --> catalog
  pg --> client
  pg --> schedule
  pg --> sqlcdb[store/postgres/sqlcdb]
  pg --> models
  sqlcdb -. pgx .-> PG
  db -. pgx .-> PG

  telegram -. HTTPS .-> TGAPI[Telegram Bot API]
  mail -. HTTPS .-> RESEND[Resend API]
  storage -. файлы .-> DISK[(PHOTOS_DIR)]
```

**Факт.** `booking.Service` зависит от интерфейса `booking.Slots`. В `main.go` его реализует `schedule.Service`, так что правило «время свободно по графику» запись берёт у графика, не импортируя его пакет.

**Факт.** `internal/models` — общие структуры JSON-ответов (`Master`, `Service`, `Booking`, `WorkingHours`, `TimeOff`, `User`). Их используют и области, и обработчики.

## 4. Сквозные механизмы бэкенда

### 4.1. Маршрутизация

**Факт.** Все маршруты регистрируются в `cmd/server/main.go` в одном `http.ServeMux` с шаблонами вида `GET /api/master/bookings/{id}`. Весь mux обёрнут в `middleware.Log`. Маршруты кабинета мастера обёрнуты в `requireAuth`. Публичные маршруты и маршруты кабинета клиента идут без обёртки, клиентская сессия проверяется внутри обработчиков. Полный список маршрутов с обработчиками: [05-implementation-map.md](05-implementation-map.md).

### 4.2. Аутентификация

Есть три способа доказать право на действие:

| Кто | Чем | Где проверяется | Карточка |
|---|---|---|---|
| Мастер | JWT в `Authorization: Bearer`, версия токена сверяется с базой на каждом запросе | `middleware.RequireAuth` | [auth/session.md](04-features/auth/session.md) |
| Клиент с конкретной записью | `cancel_token` записи в пути `/api/public/bookings/{token}` | запрос по `bookings.cancel_token` в обработчике | [booking/client-booking-page.md](04-features/booking/client-booking-page.md) |
| Клиент с аккаунтом | токен сессии в заголовке `X-Client-Token` | `sessionChat` и обработчики `client_account.go` | [client-account/telegram-login.md](04-features/client-account/telegram-login.md) |

**Факт.** Ролей у мастера нет: любой аутентифицированный пользователь работает со своим единственным профилем `masters.user_id`. Таблица `business_members` с ролями заполняется, но не читается (см. [03-data/decisions.md](03-data/decisions.md)).

### 4.3. Ошибки и ответы

**Факт** (`internal/httpx/httpx.go`):

- `httpx.JSON` пишет ответ JSON.
- `httpx.Error` пишет `{"error": "<код>", "message": "<текст на языке запроса>"}`. Код стабилен, текст берётся из `internal/i18n`.
- `httpx.Internal` пишет ошибку в лог и отвечает 500 `internal`.
- `httpx.Decode` ограничивает тело запроса 1 МБ через `http.MaxBytesReader`.

**Факт.** В `internal/i18n/i18n.go` 58 кодов ошибок с текстами на ky, ru и en. Сверка кодов, которые использует код, с этим списком расхождений не нашла. Как выбирается язык: [platform/languages.md](04-features/platform/languages.md).

### 4.4. Журналы и id запроса

Описаны в [08-operations.md](08-operations.md), раздел «Журналы».

### 4.5. Ограничение частоты

Лимитеры в памяти процесса, по IP и по другим ключам. Таблица лимитов и риски: [09-security-reliability.md](09-security-reliability.md), раздел «Ограничение частоты».

### 4.6. Транзакции и конкурентность

Где открываются транзакции и как база защищает от двойной записи на одно время, описано в [03-data/schema.md](03-data/schema.md), раздел «Транзакции и конкурентность».

### 4.7. Время и часовые пояса

**Факт.** Время записей хранится как `timestamptz`. Рабочие часы хранятся как `TIME` без пояса и читаются в поясе мастера `masters.timezone` (`store/postgres/schedule.go`, `Settings`). Если пояс не загружается, берётся `Asia/Bishkek`. Расчёт слотов идёт в поясе мастера (`schedule/slots.go`). Фронтенд форматирует время в поясе мастера, а не устройства (`frontend/web/src/time.ts`, параметр `tz`).

**Факт.** Изменить `masters.timezone` через API нельзя: поля нет в `PUT /api/master`. Это записано как пробел [GAP-02](07-gaps.md).

## 5. Фронтенд

### 5.1. Один бандл на два хоста

**Факт.** `frontend/web` собирается в одно SPA. Какую часть показать, решает nginx по порту и пути (`frontend/nginx.conf`):

- порт 80 (kaikio.com): лендинги, `/pro`, страницы мастеров `/<slug>`, страница записи `/b/<токен из 48 hex>`, `/my`;
- порт 81 (app.kaikio.com): весь SPA, то есть кабинет мастера.

**Факт.** В `main.tsx` маршруты кабинета и маршруты клиента лежат в одном роутере. Разделение хостов держится только на nginx. Функция `isAppHost` (`hosts.ts`) включает service worker только на хосте кабинета в продакшн-сборке.

### 5.2. Маршруты SPA

**Факт** (`frontend/web/src/main.tsx`):

| Путь | Экран | Раздел |
|---|---|---|
| `/login`, `/forgot`, `/reset`, `/confirm-email` | вход, восстановление и подтверждение | [auth](04-features/auth/README.md) |
| `/` | `CabinetLayout`, внутри `TodayPage` | [cabinet](04-features/cabinet/README.md) |
| `/calendar`, `/share` | календарь, ссылка и QR | [cabinet](04-features/cabinet/README.md) |
| `/clients`, `/clients/:phone` | клиенты | [clients](04-features/clients/README.md) |
| `/services` | услуги | [catalog](04-features/catalog/README.md) |
| `/profile`, `/account` | профиль, безопасность аккаунта | [profile](04-features/profile/README.md), [auth](04-features/auth/README.md) |
| `/schedule` | график | [schedule](04-features/schedule/README.md) |
| `/photos`, `/reviews` | фото, отзывы | [photos](04-features/photos/README.md), [reviews](04-features/reviews/README.md) |
| `/messages`, `/messages/:id` | чаты | [chat](04-features/chat/README.md) |
| `/b/:token` | страница записи клиента | [booking](04-features/booking/README.md) |
| `/my` | «Мои записи» | [client-account](04-features/client-account/README.md) |
| `/:slug` | страница мастера и запись | [public-page](04-features/public-page/README.md) |

### 5.3. Данные на клиенте

**Факт** (`frontend/web/src/api.ts`):

- Все вызовы API собраны в одном объекте `api`. Типы ответов описаны вручную и повторяют структуры Go. Генерации типов из схемы API нет.
- `request` всегда отправляет `X-Lang`, а при наличии токенов ещё `Authorization` и `X-Client-Token`.
- На ответ 401 с кодом `token_invalid` токен мастера стирается и происходит переход на `/login`.

**Факт.** Кэш данных держит TanStack Query. Ключи запросов — строки в коде экранов (`["master"]`, `["services"]`, `["bookings", ...]`, `["photos"]`, `["reviews"]` и другие). Общего реестра ключей нет. В `main.tsx` повтор запроса отключён для ответов 4xx.

**Факт.** В `localStorage` хранятся:

| Ключ | Что | Где |
|---|---|---|
| `kaikio_token` | JWT мастера | `api.ts` |
| `kaikio_client_session` | токен сессии клиента | `api.ts` |
| `kaikio_client` | имя и телефон клиента для следующей записи | `ConfirmStep` |
| `kaikio_lang` | выбранный язык | `i18n.ts`, `landing.js` |
| `kaikio_theme` | тема | `theme.ts`, `landing.js` |
| `kaikio_shared` | отметка шага настройки «поделиться» | `SetupCard.tsx` |

**Вывод.** Часть правил повторена во фронтенде вручную: условие «можно оставить отзыв», сегменты клиентов, свободные окна дня, нормализация телефона. Где именно, описано в карточках и в [07-gaps.md](07-gaps.md).

## 6. Границы ответственности

**Факт.** Kaikio не принимает платежей, не хранит карты и не интегрируется с календарями, кроме выгрузки файла `.ics` на странице записи. Внешние сервисы только два: Telegram Bot API и Resend.

**В репозитории не подтверждено:** настройки Cloudflare (правила, кэш, WAF) и содержимое прод-файла `.env`. В репозитории есть только примеры `.env.example` и `.env.staging.example`.
