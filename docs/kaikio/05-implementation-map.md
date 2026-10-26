# Карта реализации

Где в коде лежит каждая функция. Номера строк даны для коммита `fbc3899` и со временем сдвинутся. Пути бэкенда указаны от `backend/`, пути фронтенда от `frontend/web/src/`, если не сказано иначе.

## 1. HTTP-маршруты

Все маршруты регистрируются в `cmd/server/main.go`. «Доступ»: **JWT** — через `requireAuth`, **токен** — `cancel_token` в пути, **сессия** — заголовок `X-Client-Token`, **нет** — без проверки.

### Аккаунт мастера

| Метод и путь | Обработчик | Доступ | Карточка |
|---|---|---|---|
| `POST /api/register` | `AuthHandler.Register`, `handlers/auth.go:103` | нет | [AUTH-01](04-features/auth/register.md) |
| `POST /api/login` | `AuthHandler.Login`, `handlers/auth.go:169` | нет | [AUTH-02](04-features/auth/login.md) |
| `GET /api/me` | `AuthHandler.Me`, `handlers/auth.go:206` | JWT | [AUTH-03](04-features/auth/session.md) |
| `POST /api/me/password` | `AuthHandler.ChangePassword`, `handlers/auth.go:252` | JWT | [AUTH-04](04-features/auth/change-password.md) |
| `POST /api/me/email` | `AuthHandler.ChangeEmail`, `handlers/auth.go:329` | JWT | [AUTH-05](04-features/auth/change-email.md) |
| `POST /api/email/confirm` | `AuthHandler.ConfirmEmail`, `handlers/auth.go:386` | токен ссылки в теле | [AUTH-05](04-features/auth/change-email.md) |
| `POST /api/password/forgot` | `AuthHandler.ForgotPassword`, `handlers/auth.go:461` | нет | [AUTH-06](04-features/auth/password-reset.md) |
| `POST /api/password/reset` | `AuthHandler.ResetPassword`, `handlers/auth.go:516` | токен ссылки в теле | [AUTH-06](04-features/auth/password-reset.md) |

### Кабинет мастера

| Метод и путь | Обработчик | Слой области | Карточка |
|---|---|---|---|
| `GET /api/master` | `MasterHandler.GetProfile`, `handlers/master.go:56` | SQL в обработчике | [PRF-01](04-features/profile/master-profile.md) |
| `PUT /api/master` | `MasterHandler.PutProfile`, `handlers/master.go:82` | SQL в обработчике, `content` | [PRF-01](04-features/profile/master-profile.md) |
| `GET /api/master/services` | `ListServices`, `handlers/master.go:262` | `catalog.Service` | [CAT-01](04-features/catalog/manage-services.md) |
| `POST /api/master/services` | `CreateService`, `handlers/master.go:275` | `catalog.Service` | [CAT-01](04-features/catalog/manage-services.md) |
| `PUT /api/master/services/{id}` | `UpdateService`, `handlers/master.go:293` | `catalog.Service` | [CAT-01](04-features/catalog/manage-services.md) |
| `DELETE /api/master/services/{id}` | `DeleteService`, `handlers/master.go:317` | `catalog.Service` | [CAT-01](04-features/catalog/manage-services.md) |
| `GET /api/master/schedule` | `GetSchedule`, `handlers/master.go:348` | `schedule.Service` | [SCH-01](04-features/schedule/working-hours.md) |
| `PUT /api/master/schedule/hours` | `PutWorkingHours`, `handlers/master.go:379` | `schedule.Service` | [SCH-01](04-features/schedule/working-hours.md) |
| `POST /api/master/time-off` | `CreateTimeOff`, `handlers/master.go:425` | `schedule.Service` | [SCH-02](04-features/schedule/time-off.md) |
| `DELETE /api/master/time-off/{id}` | `DeleteTimeOff`, `handlers/master.go:458` | `schedule.Service` | [SCH-02](04-features/schedule/time-off.md) |
| `GET /api/master/bookings` | `ListBookings`, `handlers/master.go:480` | SQL в обработчике | [BKG-03](04-features/booking/master-bookings-list.md) |
| `POST /api/master/bookings` | `MasterHandler.CreateBooking`, `handlers/clients.go:28` | `booking.Service` | [BKG-02](04-features/booking/manual-booking.md) |
| `PATCH /api/master/bookings/{id}` | `UpdateBooking`, `handlers/master.go:538` | `booking.Service` | [BKG-04](04-features/booking/status-by-master.md) |
| `POST /api/master/bookings/{id}/move` | `MoveBooking`, `handlers/master.go:584` | `booking.Service` | [BKG-05](04-features/booking/move-by-master.md) |
| `GET /api/master/photos` | `ListPhotos`, `handlers/photos.go:65` | SQL в обработчике | [PHO-02](04-features/photos/manage-photos.md) |
| `POST /api/master/photos` | `UploadPhoto`, `handlers/photos.go:80` | SQL, `storage.Store` | [PHO-01](04-features/photos/upload-photo.md) |
| `PUT /api/master/photos/order` | `OrderPhotos`, `handlers/photos.go:200` | SQL в обработчике | [PHO-02](04-features/photos/manage-photos.md) |
| `DELETE /api/master/photos/{id}` | `DeletePhoto`, `handlers/photos.go:175` | SQL, `storage.Store` | [PHO-02](04-features/photos/manage-photos.md) |
| `GET /api/master/reviews` | `MasterHandler.ListReviews`, `handlers/reviews.go:214` | SQL в обработчике | [REV-03](04-features/reviews/moderate-reviews.md) |
| `PATCH /api/master/reviews/{id}` | `UpdateReview`, `handlers/reviews.go:235` | SQL в обработчике | [REV-03](04-features/reviews/moderate-reviews.md) |
| `GET /api/master/telegram` | `GetTelegram`, `handlers/notify.go:312` | SQL в обработчике | [TG-02](04-features/telegram/master-link.md) |
| `POST /api/master/telegram/link` | `LinkTelegram`, `handlers/notify.go:333` | SQL в обработчике | [TG-02](04-features/telegram/master-link.md) |
| `DELETE /api/master/telegram` | `UnlinkTelegram`, `handlers/notify.go:350` | SQL в обработчике | [TG-02](04-features/telegram/master-link.md) |
| `GET /api/master/clients` | `ListClients`, `handlers/clients.go:89` | `client.Service` | [CLI-01](04-features/clients/clients-list.md) |
| `GET /api/master/clients/{phone}` | `GetClient`, `handlers/clients.go:103` | `client.Service` | [CLI-02](04-features/clients/client-card.md) |
| `PUT /api/master/clients/{phone}/note` | `PutClientNote`, `handlers/clients.go:127` | `client.Service` | [CLI-03](04-features/clients/client-note.md) |
| `GET /api/master/chats` | `ListChats`, `handlers/chat.go:188` | SQL в обработчике | [CHT-02](04-features/chat/master-chat.md) |
| `GET /api/master/bookings/{id}/messages` | `MasterHandler.ListMessages`, `handlers/chat.go:148` | SQL в обработчике | [CHT-02](04-features/chat/master-chat.md) |
| `POST /api/master/bookings/{id}/messages` | `MasterHandler.SendMessage`, `handlers/chat.go:161` | SQL в обработчике | [CHT-02](04-features/chat/master-chat.md) |

Все маршруты кабинета мастера требуют JWT.

### Публичные маршруты

| Метод и путь | Обработчик | Доступ | Карточка |
|---|---|---|---|
| `GET /api/public/pages/{slug}` | `PageHandler.MasterPage`, `handlers/page.go:45` | нет | [PUB-02](04-features/public-page/link-preview.md) |
| `GET /api/public/masters/{slug}` | `PublicHandler.GetMaster`, `handlers/public.go:80` | нет | [PUB-01](04-features/public-page/master-page.md) |
| `GET /api/public/masters/{slug}/slots` | `GetSlots`, `handlers/public.go:129` | нет | [SCH-03](04-features/schedule/slots.md) |
| `POST /api/public/masters/{slug}/bookings` | `PublicHandler.CreateBooking`, `handlers/public.go:209` | нет; сессия необязательна | [BKG-01](04-features/booking/online-booking.md) |
| `GET /api/public/bookings/{token}` | `GetBooking`, `handlers/public.go:290` | токен | [BKG-06](04-features/booking/client-booking-page.md) |
| `POST /api/public/bookings/{token}/cancel` | `CancelBooking`, `handlers/public.go:308` | токен | [BKG-07](04-features/booking/cancel-by-client.md) |
| `POST /api/public/bookings/{token}/accept` | `AcceptBooking`, `handlers/public.go:328` | токен | [BKG-08](04-features/booking/accept-move.md) |
| `POST /api/public/bookings/{token}/reschedule` | `RescheduleBooking`, `handlers/public.go:346` | токен | [BKG-09](04-features/booking/reschedule-by-client.md) |
| `GET /api/public/bookings/{token}/messages` | `PublicHandler.ListMessages`, `handlers/chat.go:101` | токен | [CHT-01](04-features/chat/client-chat.md) |
| `POST /api/public/bookings/{token}/messages` | `PublicHandler.SendMessage`, `handlers/chat.go:114` | токен | [CHT-01](04-features/chat/client-chat.md) |
| `GET /api/public/photos/{key...}` | `ServePhoto`, `handlers/photos.go:249` | нет | [PHO-03](04-features/photos/serve-photo.md) |
| `GET /api/public/masters/{slug}/reviews` | `PublicHandler.ListReviews`, `handlers/reviews.go:134` | нет | [REV-01](04-features/reviews/public-reviews.md) |
| `POST /api/public/bookings/{token}/review` | `CreateReview`, `handlers/reviews.go:163` | токен | [REV-02](04-features/reviews/leave-review.md) |

### Кабинет клиента

| Метод и путь | Обработчик | Доступ | Карточка |
|---|---|---|---|
| `POST /api/client/login` | `StartClientLogin`, `handlers/client_account.go:35` | нет | [ACC-01](04-features/client-account/telegram-login.md) |
| `POST /api/client/login/check` | `CheckClientLogin`, `handlers/client_account.go:64` | код и секрет в теле | [ACC-01](04-features/client-account/telegram-login.md) |
| `GET /api/client/me` | `ClientMe`, `handlers/client_account.go:146` | сессия | [ACC-02](04-features/client-account/my-bookings.md) |
| `GET /api/client/bookings` | `ClientBookings`, `handlers/client_account.go:180` | сессия | [ACC-02](04-features/client-account/my-bookings.md) |
| `POST /api/client/logout` | `ClientLogout`, `handlers/client_account.go:211` | сессия | [ACC-02](04-features/client-account/my-bookings.md) |

### Служебные

| Метод и путь | Обработчик | Описание |
|---|---|---|
| `GET /health` | функция в `cmd/server/main.go` | [08-operations.md](08-operations.md), «Проверка живости» |

Всего 57 маршрутов: 8 аккаунта, 30 кабинета мастера, 13 публичных, 5 кабинета клиента, 1 служебный.

## 2. Фоновые задачи и бот

| Что | Где | Карточка |
|---|---|---|
| Опрос Telegram | `telegram.Client.Poll`, `internal/telegram/telegram.go`; запуск в `main.go` | [TG-01](04-features/telegram/bot.md) |
| Разбор сообщений боту | `Notifier.HandleUpdate`, `handlers/notify.go:174` | [TG-01](04-features/telegram/bot.md) |
| Привязка мастера `/start m_` | `HandleUpdate`, ветка `m_` | [TG-02](04-features/telegram/master-link.md) |
| Привязка записи `/start b_` | `HandleUpdate`, ветка `b_` | [TG-03](04-features/telegram/booking-link.md) |
| Вход клиента `/start l_` и контакт | `startClientLogin`, `confirmClientLogin`, `handlers/client_account.go` | [ACC-01](04-features/client-account/telegram-login.md) |
| Уведомления о событиях | `Notifier.Notify`, `handlers/notify.go`; тексты `handlers/notify_texts.go` | [TG-04](04-features/telegram/event-notifications.md) |
| Уведомления о сообщениях | `Notifier.NotifyMessage`, `handlers/notify.go` | [TG-04](04-features/telegram/event-notifications.md) |
| Напоминания | `Notifier.Reminders`, `SendReminders`, `handlers/notify.go:240`, `:258` | [TG-05](04-features/telegram/reminders.md) |
| Письма | `AuthHandler.sendLater`, `handlers/auth.go`; `internal/mail` | [08-operations.md](08-operations.md), «Почта» |

## 3. Пакеты бэкенда

| Пакет | Файлы | Что внутри | Карточки |
|---|---|---|---|
| `cmd/server` | `main.go` | сборка зависимостей, маршруты, старт и остановка | все |
| `internal/config` | `config.go` | чтение переменных окружения | [08](08-operations.md) |
| `internal/db` | `db.go` | подключение с повторами, раннер миграций | [03-data/schema.md](03-data/schema.md) |
| `internal/booking` | `booking.go`, `service.go` | статусы, таблица переходов, `Service`, интерфейсы `Repo` и `Slots` | BKG-01…BKG-10 |
| `internal/catalog` | `catalog.go` | проверка услуги, `Service` | CAT-01 |
| `internal/content` | `content.go` | блоки описания, переводы, лимиты длины | CAT-02, CAT-04 |
| `internal/schedule` | `slots.go`, `service.go` | расчёт слотов, загрузка дня, неделя, выходные | SCH-01…SCH-03 |
| `internal/client` | `client.go` | клиенты мастера, заметка | CLI-01…CLI-03 |
| `internal/store/postgres` | `booking.go`, `catalog.go`, `client.go`, `schedule.go`, `queries/*.sql`, `sqlcdb/*` | реализация `Repo` на sqlc | области выше |
| `internal/handlers` | `auth.go`, `master.go`, `clients.go`, `public.go`, `page.go`, `photos.go`, `reviews.go`, `chat.go`, `notify.go`, `notify_texts.go`, `client_account.go`, `store.go`, `blocks.go` | HTTP и старый код областей | все |
| `internal/auth` | `auth.go`, `password.go` | bcrypt, JWT, правила пароля, токены ссылок | AUTH-01…AUTH-06 |
| `internal/middleware` | `auth.go`, `log.go` | проверка JWT, журнал и перехват паники | AUTH-03, [08](08-operations.md) |
| `internal/httpx` | `httpx.go` | ответы JSON, ошибки, разбор тела | все |
| `internal/i18n` | `i18n.go` | коды ошибок и тексты, выбор языка | PLT-01 |
| `internal/ratelimit` | `ratelimit.go` | лимитеры в памяти, IP клиента | [09](09-security-reliability.md) |
| `internal/mail` | `mail.go`, `templates.go` | Resend и запись в лог, шаблоны писем | AUTH-05, AUTH-06 |
| `internal/telegram` | `telegram.go` | клиент Bot API, опрос, `Log` | TG-01…TG-05 |
| `internal/storage` | `storage.go` | `Store`, `Disk` | PHO-01…PHO-03 |
| `internal/models` | `booking.go`, `user.go` | структуры ответов | все |

Общие помощники старого кода в `handlers/store.go`: `masterCols`, `scanMaster`, `masterByUser`, `masterBySlug`, `bookingCols`, `scanBooking`, `slugRe`, `reservedSlugs`, `normalizePhone`, `normalizeInstagram`, `newToken`, `parseLocalTime`.

## 4. Фронтенд

### Каркас и данные

| Файл | Что внутри | Карточки |
|---|---|---|
| `main.tsx` | роутер, `QueryClient`, регистрация service worker | [02-architecture.md](02-architecture.md) |
| `api.ts` | все вызовы API, типы, хранение токенов | все |
| `hosts.ts` | определение хоста, адреса кабинета и публичной части | PUB-01, CAB-04, PLT-02 |
| `i18n.ts`, `locales/` | языки интерфейса | PLT-01 |
| `theme.ts` | тема | PLT-02 |
| `time.ts` | форматирование времени, денег, телефона в поясе мастера | многие |
| `blocks.ts` | ключи блоков описания | CAT-02 |
| `translations.ts` | `localize`: подстановка перевода | CAT-04 |
| `photo.ts` | уменьшение фото в браузере | PHO-01 |
| `components/ui.tsx` | кнопки, поля, листы, вкладки языков, `useDesktop` | все |
| `components/ProfileForm.tsx` | форма профиля и онбординга | PRF-01 |
| `components/Chat.tsx` | окно чата | CHT-01, CHT-02 |
| `components/Stars.tsx` | звёзды, карточка отзыва | REV-01…REV-03 |
| `components/Logo.tsx` | логотип | — |

### Экраны клиента

| Файл | Маршрут | Карточки |
|---|---|---|
| `pages/book/BookPage.tsx` и соседние файлы (`MasterHome`, `ServiceView`, `TimeStep`, `ConfirmStep`) | `/:slug` | PUB-01, BKG-01, BKG-09, SCH-03 |
| `pages/book/DonePage.tsx` | `/b/:token` | BKG-06, BKG-07, BKG-08, CHT-01, REV-02, TG-03 |
| `pages/book/MyPage.tsx` | `/my` | ACC-01, ACC-02 |
| `pages/book/Reviews.tsx`, `Gallery.tsx` | части `/:slug` | REV-01, PHO-03 |

### Экраны мастера

| Файл | Маршрут | Карточки |
|---|---|---|
| `pages/LoginPage.tsx` | `/login` | AUTH-01, AUTH-02 |
| `pages/PasswordPages.tsx` | `/forgot`, `/reset`, `/confirm-email` | AUTH-05, AUTH-06 |
| `pages/cabinet/CabinetLayout.tsx` | обёртка кабинета | CAB-01, AUTH-03 |
| `pages/cabinet/TodayPage.tsx` | `/` | CAB-02 |
| `pages/cabinet/CalendarPage.tsx`, `WeekView.tsx`, `BookingSheet.tsx`, `DayOffSheet.tsx`, `days.ts` | `/calendar` | CAB-03, BKG-04, BKG-05, SCH-02 |
| `pages/cabinet/NewBookingSheet.tsx` | лист из любого экрана | BKG-02 |
| `pages/cabinet/ClientsPage.tsx`, `ClientPage.tsx` | `/clients`, `/clients/:phone` | CLI-01…CLI-03 |
| `pages/cabinet/ServicesPage.tsx`, `serviceTemplates.ts` | `/services` | CAT-01…CAT-04 |
| `pages/cabinet/SchedulePage.tsx` | `/schedule` | SCH-01, SCH-02 |
| `pages/cabinet/ProfilePage.tsx` | `/profile` | PRF-01, TG-02 |
| `pages/cabinet/AccountPage.tsx` | `/account` | AUTH-04, AUTH-05 |
| `pages/cabinet/PhotosPage.tsx` | `/photos` | PHO-01, PHO-02 |
| `pages/cabinet/ReviewsPage.tsx` | `/reviews` | REV-03 |
| `pages/cabinet/ChatsPage.tsx` | `/messages`, `/messages/:id` | CHT-02 |
| `pages/cabinet/SharePage.tsx`, `qr.ts`, `SetupCard.tsx` | `/share` и карточка на «Сегодня» | CAB-04 |
| `pages/cabinet/Split.tsx` | список с карточкой рядом на компьютере | CAB-01 |

### Лендинги

| Файл | Адрес | Карточка |
|---|---|---|
| `frontend/landing/index.html` | kaikio.com | [PLT-03](04-features/platform/landings.md) |
| `frontend/landing/pro/index.html` | kaikio.com/pro | [PLT-03](04-features/platform/landings.md) |
| `frontend/landing/landing.js`, `landing.css` | общие | [PLT-03](04-features/platform/landings.md) |

## 5. Инфраструктура

| Файл | Что | Описание |
|---|---|---|
| `docker-compose.yml` | прод: `db`, `app`, `frontend`, `cloudflared` | [08-operations.md](08-operations.md) |
| `docker-compose.staging.yml` | staging | [08-operations.md](08-operations.md) |
| `backend/Dockerfile`, `frontend/Dockerfile` | сборка образов | [08-operations.md](08-operations.md) |
| `frontend/nginx.conf`, `frontend/api.inc` | маршрутизация хостов и прокси `/api` | [08-operations.md](08-operations.md), [PUB-02](04-features/public-page/link-preview.md) |
| `Makefile` | команды разработки и тестов | [08-operations.md](08-operations.md), [10-testing.md](10-testing.md) |
| `.github/workflows/ci.yml` | CI | [10-testing.md](10-testing.md) |
| `backend/.golangci.yml` | линтеры и правила слоёв | [02-architecture.md](02-architecture.md), [10-testing.md](10-testing.md) |
| `backend/sqlc.yaml` | генерация `sqlcdb` | [10-testing.md](10-testing.md) |
| `e2e/` | сценарии Playwright | [10-testing.md](10-testing.md) |
| `.env.example`, `.env.staging.example` | список переменных | [08-operations.md](08-operations.md) |

## 6. Тесты

Какие тесты покрывают какую функцию, сказано в разделе «Тестирование» каждой карточки. Сводка и результаты прогона: [10-testing.md](10-testing.md).
