# Эксплуатация

Как Kaikio запускается, настраивается, разворачивается и что пишет в журналы. Порядок работы с ветками и выпусками описан в `docs/workflow.md` и здесь не повторяется. Безопасность конфигурации разобрана в [09-security-reliability.md](09-security-reliability.md).

## Окружения

| Окружение | Адреса | Compose | Порты на хосте | Ветка |
|---|---|---|---|---|
| Прод | `kaikio.com`, `app.kaikio.com` | `docker-compose.yml` (проект `kaikio`) | `5432` (база), `8080` (API), `3000` (лендинги и страницы записи), `3001` (кабинет) | последний тег на `main` (`docs/workflow.md`) |
| Staging | `staging.kaikio.com`, `app-staging.kaikio.com` | `docker-compose.staging.yml` (проект `kaikio-staging`) | только `3100` и `3101`; база и API наружу не открыты | `stage` |
| Разработка | `localhost:5173` | `make web-dev` и API локально | `5173`, API `8080` | любая |
| Тесты | — | `make test-db`: Postgres на `5433` | `5433` | — |

**Факт** (комментарий в `docker-compose.staging.yml`). У staging нет своего туннеля: `cloudflared` прода направляет `staging.kaikio.com` на `host.docker.internal:3100`, `app-staging.kaikio.com` на `:3101`. Значит, staging доступен извне, только пока работает прод-туннель.

**В репозитории не подтверждено:** маршруты туннеля для прода (они задаются в панели Cloudflare по `TUNNEL_TOKEN`), путь к рабочим копиям на Mac, настройки сна Mac.

## Конфигурация

**Факт.** Все настройки API — переменные окружения, их читает `config.Load` (`backend/internal/config/config.go`). Файлов конфигурации нет. Пустое значение считается незаданным (`getEnv`).

| Переменная | По умолчанию в коде | Задано в compose прода | Для чего |
|---|---|---|---|
| `APP_PORT` | `8080` | `${APP_PORT:-8080}` | порт API |
| `JWT_SECRET` | есть значение для разработки (не приводится) | `${JWT_SECRET:-…}` с тем же значением для разработки | подпись JWT мастера ([auth/](04-features/auth/README.md)) |
| `POSTGRES_HOST`, `POSTGRES_PORT` | `localhost`, `5432` | `db`, `5432` | адрес базы |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | значения для разработки | из `.env`, иначе значения для разработки | доступ к базе; DSN с `sslmode=disable` |
| `APP_URL` | `http://localhost:5173` | `https://app.kaikio.com` | ссылки на кабинет в письмах и Telegram |
| `PUBLIC_URL` | `https://kaikio.com` | не задано (действует значение по умолчанию); staging: `https://staging.kaikio.com` | ссылки на страницы записи в Telegram |
| `WEB_INDEX_URL` | `http://frontend:81/index.html` | не задано | откуда API берёт `index.html` для превью ссылок ([public-page/link-preview.md](04-features/public-page/link-preview.md)) |
| `PHOTOS_DIR` | `data/photos` | `/data/photos` (том `photos`) | каталог файлов фото ([photos/](04-features/photos/README.md)) |
| `RESEND_API_KEY` | пусто | из `.env` | отправка писем; пусто — письма в журнал |
| `MAIL_FROM` | `Kaikio <noreply@kaikio.com>` | то же | отправитель писем |
| `MAIL_REPLY_TO` | пусто | из `.env` | адрес для ответа |
| `TELEGRAM_BOT_TOKEN` | пусто | из `.env` | бот; пусто — сообщения в журнал ([telegram/bot.md](04-features/telegram/bot.md)) |
| `LOG_FORMAT` | `text` | `${LOG_FORMAT:-text}` | `text` или `json` |
| `TUNNEL_TOKEN` | — | из `.env`, только у `cloudflared` | подключение туннеля |

- **Факт.** Список переменных с пояснениями — `.env.example` и `.env.staging.example`. Сами `.env` в git не попадают (`README.md`).
- **Факт.** `.env.example` и комментарий в `telegram.go` требуют отдельных ботов для прода и staging: опрашивать бота может только один процесс.
- **Факт.** Код не проверяет, что `JWT_SECRET` заменён: при пустом или незаданном значении API стартует со значением для разработки ([09-security-reliability.md](09-security-reliability.md)).
- **Факт.** `.env.staging.example` не содержит строки `TELEGRAM_BOT_TOKEN`, хотя `docker-compose.staging.yml` её читает.

Фронтенду переменные окружения не нужны: адреса API и хостов выводятся из адреса страницы в `frontend/web/src/hosts.ts` ([02-architecture.md](02-architecture.md), раздел 5.1).

## Развёртывание

**Факт.** Состав прода (`docker-compose.yml`):

| Сервис | Образ | Перезапуск | Тома | Проверка здоровья |
|---|---|---|---|---|
| `db` | `postgres:16-alpine` | `unless-stopped` | `pgdata` | `pg_isready` каждые 5 с |
| `app` | сборка `backend/Dockerfile` | `unless-stopped`, `stop_grace_period: 30s` | `photos` | нет |
| `frontend` | сборка `frontend/Dockerfile` | `unless-stopped` | — | нет |
| `cloudflared` | `cloudflare/cloudflared:latest` | `unless-stopped` | — | нет |

Сборка:

- **API** (`backend/Dockerfile`): Go 1.26 на Alpine собирает статический бинарник `server`, итоговый образ `alpine:3.20` содержит бинарник и каталог `migrations`.
- **Фронтенд** (`frontend/Dockerfile`): Node 24 выполняет `npm ci` и `npm run build`, итоговый образ `nginx:1.27-alpine` получает `nginx.conf`, `api.inc`, лендинги и собранное приложение. Ссылки на `landing.css` и `landing.js` получают `?v=<время сборки>` ([platform/landings.md](04-features/platform/landings.md)).
- Маршрутизация хостов в nginx: [public-page/link-preview.md](04-features/public-page/link-preview.md) и [02-architecture.md](02-architecture.md), раздел 5.1.

Обновление:

- Staging: `git pull` и `docker compose -f docker-compose.staging.yml --env-file .env.staging up -d --build` (`docs/workflow.md`, шаг 4).
- Прод: `docker compose up -d --build` (`README.md`, `make up`) после выпуска и только по команде владельца (`docs/workflow.md`, раздел «Деплой»).
- **Факт.** Миграции применяются при старте API ([03-data/schema.md](03-data/schema.md), раздел «Миграции»). Отдельной команды миграций и отката нет.
- **Вывод.** Обновление пересобирает и перезапускает контейнеры на месте: на время остановки старого API и старта нового сайт отвечает ошибками. Сине-зелёного развёртывания нет.
- **Факт.** `cloudflared` использует тег `latest`, остальные образы закреплены по версии.

## Запуск и остановка

Порядок старта описан в [02-architecture.md](02-architecture.md), раздел 2. Здесь — то, что важно при эксплуатации.

**Старт** (`cmd/server/main.go`):

- Подключение к базе: до 10 попыток через 2 секунды, каждая с проверкой `Ping` за 3 секунды (`db.Connect`). Подключение и миграции укладываются в общий лимит 30 секунд; не уложились — процесс завершается, Docker перезапускает контейнер.
- Бот Telegram: до 5 попыток `getMe` с паузами 2, 4, 8, 16 секунд, всего не дольше 30 секунд. **Факт:** пока это не закончится, API не принимает запросы (комментарий в `main.go`).
- Без `RESEND_API_KEY` в журнал пишется предупреждение, письма уходят в журнал.

**Остановка:**

1. `SIGTERM` или `Ctrl+C` отменяет контекст: опрос Telegram и цикл напоминаний завершаются.
2. `srv.Shutdown` ждёт текущие запросы до 20 секунд.
3. `notify.Wait()` ждёт отправку уведомлений `Notify`.
4. Docker даёт контейнеру 30 секунд (`stop_grace_period`), затем убивает процесс.

**Факт.** Уведомления о сообщениях чата (`NotifyMessage`) и письма (`sendLater`) в ожидание не входят: при остановке они могут не уйти ([02-architecture.md](02-architecture.md), раздел 2).

**Вывод.** Пока Mac выключен или спит, сайт недоступен, а напоминания, срок которых прошёл, не отправляются ([telegram/reminders.md](04-features/telegram/reminders.md)).

## Проверка живости

- **Факт.** `GET /health` отвечает `{"status":"ok"}` всегда, когда процесс принимает запросы (`cmd/server/main.go`). База и бот не проверяются.
- **Факт.** nginx проксирует `/health` на обоих портах (`frontend/api.inc`), поэтому проверка доступна снаружи: `https://kaikio.com/health`.
- **Факт.** `/health` не попадает в журнал запросов (`middleware.Log`).
- **Факт.** В compose у `app` нет `healthcheck`; внешнего мониторинга в репозитории нет. ADR 0004 требует мониторинг `/health` до пилота.

## Журналы

**Факт.** API пишет в стандартный вывод через `log/slog`: текстом или JSON по `LOG_FORMAT` (`setupLogger`). Сообщения пакета `log` (`log.Printf` в `notify.go`, `telegram.go`, `mail.go`, `auth.go`) после `slog.SetDefault` идут через тот же обработчик с уровнем INFO (поведение стандартной библиотеки Go).

Журнал запросов (`middleware.Log`):

- одна строка на запрос: метод, шаблон маршрута (`r.Pattern`), статус, время в миллисекундах, `request_id`;
- в журнал идёт шаблон маршрута, а не путь, чтобы не записывать токены записей (комментарий в коде);
- `request_id` — заголовок `CF-Ray` от Cloudflare или случайные 16 hex-символов; возвращается в `X-Request-ID`;
- паника перехватывается: в журнал пишется стек, клиент получает 500 `internal`.

Ошибки 500 пишет `httpx.Internal` с маршрутом и `request_id`.

Что ещё попадает в журнал:

| Источник | Что пишется | Риск |
|---|---|---|
| `mail.Log` (нет `RESEND_API_KEY`) | адрес, тема и полный текст письма | в тексте ссылки сброса пароля и подтверждения e-mail с токенами |
| `telegram.Log` (нет бота) | чат и полный текст сообщения | ссылки `/b/<token>` на записи клиентов ([telegram/bot.md](04-features/telegram/bot.md)) |
| ошибка отправки письма | адрес получателя | персональные данные в журнале |
| `Poll`, `SendReminders`, `Notify` | текст ошибки | — |

- **Факт.** В compose нет настроек `logging`: ротация журналов зависит от настроек Docker на машине (**в репозитории не подтверждено**).
- Чтение журнала API: `make logs` (`Makefile`).

## Почта

- **Факт.** Отправитель выбирается при старте: `mail.Resend` при заданном `RESEND_API_KEY`, иначе `mail.Log` (`main.go`).
- **Факт.** Письма три: подтверждение нового e-mail (`ConfirmEmail`), уведомление на старый адрес о смене e-mail (`EmailChanged`), сброс пароля (`PasswordReset`) (`internal/mail/templates.go`). Язык выбора описан в [platform/languages.md](04-features/platform/languages.md).
- **Факт.** Отправка в фоне (`AuthHandler.sendLater`): горутина с лимитом 30 секунд, HTTP-клиент Resend с таймаутом 15 секунд. Ответ 300 и выше считается ошибкой. Повторов нет, ошибка только пишется в журнал.
- **Факт.** Ответ API не зависит от результата отправки: пользователь не узнает, что письмо не ушло.
- **В репозитории не подтверждено:** настройки домена в Resend (SPF, DKIM), лимиты тарифа.

## Резервные копии

**Факт.** В репозитории нет скриптов и задач резервного копирования базы и фото: в `scripts/` только `session-start.sh`. ADR 0004 записывает ежедневный бэкап в R2 как обязательный до пилота. Пробел: [07-gaps.md](07-gaps.md), GAP-05. План: [06-scaling.md](06-scaling.md), рекомендация 1.1.

## Частые операции

| Задача | Как | Источник |
|---|---|---|
| Поднять стек локально | `cp .env.example .env`, заполнить секреты, `make up` | `README.md`, `Makefile` |
| Остановить | `make down` | `Makefile` |
| Тесты Go с базой | `make test-db`, затем `make test` | `Makefile`, [10-testing.md](10-testing.md) |
| Линтеры | `make lint` | `Makefile` |
| Пересобрать `sqlcdb` | `make sqlc` (sqlc v1.31.1) | `Makefile` |
| Фронтенд в режиме разработки | `make web-dev` (прокси `/api` на `:8080`) | `Makefile` |
| Посмотреть, запустился ли бот | строка `telegram bot @… started` или `telegram bot not started` в журнале | `main.go` |
