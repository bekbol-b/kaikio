# Тестирование

Какие тесты есть, что проверяет CI и что показал прогон при написании документации. Какие тесты покрывают конкретную функцию, сказано в разделе 9 её карточки.

## Виды тестов

| Вид | Где | Чем | База |
|---|---|---|---|
| Unit-тесты Go | `backend/internal/{auth,booking,catalog,client,content,ratelimit,schedule,storage,telegram,middleware}`; сервисы `client` и `schedule` проверяются с репозиторием в памяти (`fakeRepo`) | `go test` | не нужна |
| Интеграционные тесты Go | `backend/internal/handlers`, `backend/internal/db` | `go test` с настоящим Postgres | `KAIKIO_TEST_DATABASE_URL`; локально `make test-db` поднимает Postgres на `5433` |
| e2e | `e2e/tests/*.spec.ts` | Playwright, один проект `mobile` (Pixel 7) | API и собранный фронтенд (`vite preview` на `4173`) |
| Проверки фронтенда | `frontend/web` | `oxlint` (`npm run lint`), `tsc -b` в `npm run build` | — |
| Unit-тесты фронтенда | — | **Факт:** нет. Файлов `*.test.*` в `frontend/web/src` нет, тестового раннера в `package.json` нет | — |

**Факт** (`docs/workflow.md`, раздел «Тесты»). Правило проекта: базу в интеграционных тестах не подменять, баг исправлять вместе с тестом, который его ловит.

## CI

**Факт** (`.github/workflows/ci.yml`). CI запускается на каждый PR и на пуш в `main` и `stage`; новый запуск для той же ветки отменяет старый.

| Задача | Шаги |
|---|---|
| Backend (Go) | `gofmt`, `go vet`, `golangci-lint` v2.15.0 (в том числе правила слоёв `depguard`, [02-architecture.md](02-architecture.md), раздел 3), `sqlc generate` и проверка, что `sqlcdb` не изменился, `go test -race -count=1 ./...` с Postgres 16 |
| Frontend | `npm ci`, `npm run lint`, `npm run build`, сборка сохраняется на 3 дня |
| E2E (после двух первых) | сборка и запуск API с Postgres, сборка и `vite preview` фронтенда, ожидание `/health`, `npx playwright test`; при падении — журналы и отчёт Playwright |

- **Факт.** e2e в CI запускает API без `TELEGRAM_BOT_TOKEN` и `RESEND_API_KEY`: бот и почта работают как журнал.
- **Вывод.** Миграции на копии прод-данных CI не проверяет. Тест `TestStaffClientsBackfill` проверяет перенос данных миграции 0017 на синтетических данных, `TestCustomersMigrationKeepsBookings` и `TestCustomersConstraints` — что 0018 не меняет записи и держит ограничения `customers`.

## Состав тестов Go

| Пакет | Тесты |
|---|---|
| `internal/auth` | `TestValidatePassword`, `TestShortEmailNameIsNotBanned`, `TestResetToken` |
| `internal/booking` | `TestCanChange`, `TestCanMove` |
| `internal/catalog` | `TestClean` |
| `internal/client` | `TestSetNote` |
| `internal/content` | `TestCleanBlocks`, `TestCleanTexts` |
| `internal/db` | `TestRunMigrations`, `TestSchemaRules`, `TestMigrationNumbers`, `TestStaffClientsBackfill` |
| `internal/handlers` | `TestAccountSecurity`, `TestLoginRateLimit`, `TestDescriptionBlocks`, `TestBookingFlow`, `TestChat`, `TestClientAccount`, `TestManualBookingAndClients`, `TestRelDay`, `TestTelegram`, `TestWithPreview`, `TestWithPreviewDollar`, `TestPreviewDescription`, `TestMasterPage`, `TestMoney`, `TestCachedShell`, `TestPhotos`, `TestMoveAndReschedule`, `TestShortName`, `TestReviews`, `TestScheduleTemplates`, `TestBookingStatus`, `TestNormalizePhone`, `TestNormalizeInstagram`, `TestTranslations` |
| `internal/middleware` | `TestLog` |
| `internal/ratelimit` | `TestLimiter`, `TestCheckFail`, `TestSweep` |
| `internal/schedule` | `TestSetWeek`, `TestAddTimeOff`, `TestFitsAndDays`, `TestSlotsRespectBreaks`, `TestSlotsDayOff`, `TestSlotsSkipBusyAndTimeOff`, `TestSlotsMinNoticeAndHorizon`, `TestFits`, `TestValidateWeek`, `TestParseHHMM`, `TestDayLoad`, `TestCycleWorks`, `TestSlotsFollowCycle` |
| `internal/storage` | `TestDisk` |
| `internal/telegram` | `TestClient`, `TestStartUsername` |

Без тестов: `cmd/server`, `internal/config`, `internal/httpx`, `internal/i18n`, `internal/mail`, `internal/models`, `internal/store/postgres` и `sqlcdb` (последние покрываются через `handlers` и сервисы).

## Сценарии e2e

| Файл | Сценарий |
|---|---|
| `booking.spec.ts` | клиент открывает страницу мастера и записывается |
| `chat.spec.ts` | клиент и мастер переписываются по записи |
| `days-off.spec.ts` | мастер берёт выходной из календаря |
| `desktop.spec.ts` | мастер работает в кабинете на компьютере |
| `details.spec.ts` | описание услуги из шаблона доходит до страницы записи |
| `my.spec.ts` | «Мои записи» без бота |
| `photos.spec.ts` | мастер добавляет фото, клиенты их видят |
| `reschedule.spec.ts` | клиент переносит запись |
| `reviews.spec.ts` | клиент оставляет отзыв, мастер скрывает текст |
| `translations.spec.ts` | клиенты видят тексты мастера на своём языке |

## Результаты прогона 25.10.2026

Прогон сделан в облачной среде на коммите `fbc3899` (Go 1.26.0, Postgres 16 на порту `5433`). Код не менялся.

| Проверка | Команда | Результат |
|---|---|---|
| Тесты Go с гонками | `go test -count=1 -race -p 1 ./...` | **прошли**, код выхода 0, все 12 пакетов с тестами `ok` |
| Тесты Go с покрытием | `go test -count=1 -p 1 -v -coverpkg=./internal/... -coverprofile=… ./...` | все 57 тестов верхнего уровня `PASS`; код выхода 1 из-за ошибки среды `go: no such tool "covdata"` для пакетов без тестов (не из-за тестов) |
| Покрытие | `go tool cover -func` | **71.9%** операторов `internal/...` |
| `gofmt -l .` | | пусто |
| `go vet ./...` | | код выхода 0 |
| `golangci-lint` | | **не выполнен**: установленная версия 2.5.0 собрана Go 1.25 и отказывается работать с модулем Go 1.26; CI использует v2.15.0 |
| Проверка `sqlc` | | **не выполнена**: `sqlc` в среде нет |
| Линтер фронтенда | `npm run lint` | код выхода 0, 20 предупреждений: 17 `react(purity)` (вызов `Date.now`/`new Date` при отрисовке), 2 `react(set-state-in-effect)`, 1 `react(refs)` |
| Сборка фронтенда | `npm run build` | код выхода 0; главный чанк 596.72 кБ (gzip 178.95 кБ), предупреждение о чанке больше 500 кБ; precache service worker — 10 записей, 625.90 КиБ |
| e2e | `make e2e` | **не запускались** |

Покрытие по пакетам (блоки профиля объединены по всем тестовым бинарникам):

| Пакет | Покрытие |
|---|---|
| `internal/client`, `internal/httpx` | 100% |
| `internal/content` | 97.0% |
| `internal/ratelimit` | 96.7% |
| `internal/auth` | 93.9% |
| `internal/catalog` | 93.3% |
| `internal/schedule` | 93.2% |
| `internal/booking` | 87.2% |
| `internal/middleware` | 86.3% |
| `internal/store/postgres/sqlcdb` | 76.4% |
| `internal/storage` | 75.0% |
| `internal/store/postgres` | 71.4% |
| `internal/i18n` | 70.4% |
| `internal/telegram` | 68.2% |
| `internal/handlers` | 67.3% |
| `internal/db` | 62.0% |
| `internal/mail` | 51.1% (`mail.go` 0%: отправка через Resend не тестируется) |
| `internal/config` | 0% |

Файлы `handlers` с наименьшим покрытием: `master.go` 52.4%, `public.go` 63.7%, `auth.go` 65.3%, `clients.go` 65.4%, `photos.go` 67.8%.

## Чего не хватает

Каждый пункт — **вывод** из состава тестов. Подробности в разделе 9 карточек.

| Пробел | Почему важно | Где описано |
|---|---|---|
| Нет unit-тестов фронтенда | правила, повторённые во фронтенде (`cycleWorks`, правило «визита», сегменты клиентов, состояния `DonePage`), не проверяются | [cabinet/README.md](04-features/cabinet/README.md), [clients/clients-list.md](04-features/clients/clients-list.md) |
| Нет теста на полноту словаря ошибок сервера | новый код ошибки без перевода покажется пользователю как код | [platform/languages.md](04-features/platform/languages.md) |
| Нет тестов `i18n.FromRequest` | выбор языка писем и ошибок | [platform/languages.md](04-features/platform/languages.md) |
| Нет тестов на конкуренцию записи | гонку закрывает только ограничение базы, тест на одновременные запросы не найден | [03-data/schema.md](03-data/schema.md), «Защита от двойной записи» |
| Нет теста на расхождение длительности снимка и услуги при переносе клиентом | известный дефект интерфейса | [booking/reschedule-by-client.md](04-features/booking/reschedule-by-client.md) |
| Нет тестов `normalizePhone` с иностранными номерами без «+» | один клиент может стать двумя | [booking/online-booking.md](04-features/booking/online-booking.md) |
| Нет e2e на отмену и согласие с переносом | частые действия клиента | [booking/cancel-by-client.md](04-features/booking/cancel-by-client.md), [booking/accept-move.md](04-features/booking/accept-move.md) |
| Нет нагрузочных тестов | пределы из [06-scaling.md](06-scaling.md) не измерены | [06-scaling.md](06-scaling.md), B.3 |
| Нет проверки восстановления из резервной копии | резервных копий нет | [08-operations.md](08-operations.md) |
| e2e только на мобильном Chromium | Safari на iPhone не проверяется | `e2e/playwright.config.ts` |
