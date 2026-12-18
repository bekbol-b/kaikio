# Kaikio: техническая документация

Документация описывает код ветки `stage` на коммите `fbc3899` (25.10.2026). Всё, что здесь сказано, проверено по коду, миграциям и конфигурации репозитория. Где проверить не удалось, стоит пометка «В репозитории не подтверждено».

Как читать пометки:

- **Факт**: прямо видно в коде, миграции или конфиге, рядом указан путь.
- **Вывод**: следует из нескольких фактов, но нигде не записан.
- **Гипотеза**: правдоподобно, но не проверено.
- **Рекомендация**: предложение, в коде его нет.

Один факт описан в одном месте. Остальные документы дают ссылку на это место.

## Дерево документов

```
docs/kaikio/
├── 00-index.md                  этот файл: инвентарь и навигация
├── 01-overview.md               продукт, роли, стек, словарь
├── 02-architecture.md           модули, слои, зависимости, потоки
├── 03-data/
│   ├── schema.md                все таблицы, ER-схемы, миграции, транзакции
│   └── decisions.md             решения по данным и их цена
├── 04-features/                 карточки функций по разделам
│   ├── auth/                    аккаунт мастера
│   ├── profile/                 профиль мастера
│   ├── catalog/                 услуги и тексты страницы
│   ├── schedule/                график и слоты
│   ├── booking/                 записи
│   ├── clients/                 клиентская база
│   ├── reviews/                 отзывы
│   ├── photos/                  фото работ
│   ├── chat/                    чат по записи
│   ├── telegram/                бот, уведомления, напоминания
│   ├── client-account/          кабинет клиента «Мои записи»
│   ├── public-page/             публичная страница мастера
│   ├── cabinet/                 экраны кабинета мастера
│   └── platform/                языки, тема, PWA, лендинги
├── 05-implementation-map.md     где что лежит в коде
├── 06-scaling.md                масштабирование и план
├── 07-gaps.md                   пробелы, дефекты, неподтверждённое
├── 08-operations.md             запуск, конфиг, деплой, журналы
├── 09-security-reliability.md   безопасность и надёжность
└── 10-testing.md                тесты и их результаты
```

## Статусы инвентаря

- **готово**: карточка написана, все 10 разделов заполнены по коду.
- **описано в документе**: инфраструктурный пункт, описан в разделе указанного документа.
- **пробел**: функции нет в коде или она неполная, запись в `07-gaps.md`.
- **не начато**: описание ещё не написано.

## Инвентарь

Инвентарь — список того, что должно быть покрыто, а не список файлов. Точка входа — HTTP-маршрут, экран, фоновая задача или команда бота, с которой начинается функция.

### Аккаунт мастера

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| AUTH-01 | Регистрация мастера | API + UI | `POST /api/register`; экран `/login?mode=register` | готово | [auth/register.md](04-features/auth/register.md) |
| AUTH-02 | Вход мастера | API + UI | `POST /api/login`; экран `/login` | готово | [auth/login.md](04-features/auth/login.md) |
| AUTH-03 | Сессия мастера: токен, проверка версии, `/api/me`, выход | API + middleware + UI | `middleware.RequireAuth`; `GET /api/me`; `logout()` во фронтенде | готово | [auth/session.md](04-features/auth/session.md) |
| AUTH-04 | Смена пароля | API + UI | `POST /api/me/password`; экран `/account` | готово | [auth/change-password.md](04-features/auth/change-password.md) |
| AUTH-05 | Смена email с подтверждением | API + UI | `POST /api/me/email`, `POST /api/email/confirm`; экраны `/account`, `/confirm-email` | готово | [auth/change-email.md](04-features/auth/change-email.md) |
| AUTH-06 | Восстановление пароля | API + UI | `POST /api/password/forgot`, `POST /api/password/reset`; экраны `/forgot`, `/reset` | готово | [auth/password-reset.md](04-features/auth/password-reset.md) |

### Профиль мастера

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| PRF-01 | Создание и правка профиля, адрес страницы, публикация | API + UI | `GET`, `PUT /api/master`; онбординг в кабинете, экран `/profile` | готово | [profile/master-profile.md](04-features/profile/master-profile.md) |

### Услуги и тексты страницы

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| CAT-01 | Управление услугами | API + UI | `GET`, `POST /api/master/services`; `PUT`, `DELETE /api/master/services/{id}`; экран `/services` | готово | [catalog/manage-services.md](04-features/catalog/manage-services.md) |
| CAT-02 | Блоки описания услуги и «о мастере» | Правила + UI | `content.ServiceBlocks`, `content.AboutBlocks`; `DetailsEditor`, `ProfileForm` | готово | [catalog/description-blocks.md](04-features/catalog/description-blocks.md) |
| CAT-03 | Шаблоны описаний услуг | UI | `serviceTemplates.ts` | готово | [catalog/service-templates.md](04-features/catalog/service-templates.md) |
| CAT-04 | Переводы текстов мастера и услуг | API + UI | поле `translations` в `PUT /api/master` и в услугах; `TextLangTabs`, `localize` | готово | [catalog/translations.md](04-features/catalog/translations.md) |

### График и слоты

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| SCH-01 | Рабочие часы и шаблоны графика | API + UI | `GET /api/master/schedule`, `PUT /api/master/schedule/hours`; экран `/schedule` | готово | [schedule/working-hours.md](04-features/schedule/working-hours.md) |
| SCH-02 | Выходные и перерывы | API + UI | `POST /api/master/time-off`, `DELETE /api/master/time-off/{id}`; `DayOffSheet` | готово | [schedule/time-off.md](04-features/schedule/time-off.md) |
| SCH-03 | Расчёт свободных слотов | API + правила | `GET /api/public/masters/{slug}/slots`; `schedule.Slots`, `schedule.Fits` | готово | [schedule/slots.md](04-features/schedule/slots.md) |

### Записи

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| BKG-01 | Онлайн-запись клиентом | API + UI | `POST /api/public/masters/{slug}/bookings`; экран `/:slug` | готово | [booking/online-booking.md](04-features/booking/online-booking.md) |
| BKG-02 | Ручная запись мастером | API + UI | `POST /api/master/bookings`; `NewBookingSheet` | готово | [booking/manual-booking.md](04-features/booking/manual-booking.md) |
| BKG-03 | Список записей мастера | API | `GET /api/master/bookings` | готово | [booking/master-bookings-list.md](04-features/booking/master-bookings-list.md) |
| BKG-04 | Смена статуса мастером | API + UI | `PATCH /api/master/bookings/{id}`; `BookingSheet` | готово | [booking/status-by-master.md](04-features/booking/status-by-master.md) |
| BKG-05 | Перенос записи мастером | API + UI | `POST /api/master/bookings/{id}/move`; `BookingSheet` | готово | [booking/move-by-master.md](04-features/booking/move-by-master.md) |
| BKG-06 | Страница записи у клиента | API + UI | `GET /api/public/bookings/{token}`; экран `/b/:token` | готово | [booking/client-booking-page.md](04-features/booking/client-booking-page.md) |
| BKG-07 | Отмена записи клиентом | API + UI | `POST /api/public/bookings/{token}/cancel` | готово | [booking/cancel-by-client.md](04-features/booking/cancel-by-client.md) |
| BKG-08 | Согласие клиента с переносом | API + UI | `POST /api/public/bookings/{token}/accept` | готово | [booking/accept-move.md](04-features/booking/accept-move.md) |
| BKG-09 | Перенос записи клиентом | API + UI | `POST /api/public/bookings/{token}/reschedule`; экран `/:slug?move=` | готово | [booking/reschedule-by-client.md](04-features/booking/reschedule-by-client.md) |
| BKG-10 | Журнал событий записи | Данные | `booking.Service` → `Repo.AddEvent` | готово | [booking/booking-history.md](04-features/booking/booking-history.md) |

### Клиентская база

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| CLI-01 | Список клиентов и сегменты | API + UI | `GET /api/master/clients`; экран `/clients` | готово | [clients/clients-list.md](04-features/clients/clients-list.md) |
| CLI-02 | Карточка клиента | API + UI | `GET /api/master/clients/{phone}`; экран `/clients/:phone` | готово | [clients/client-card.md](04-features/clients/client-card.md) |
| CLI-03 | Заметка о клиенте | API + UI | `PUT /api/master/clients/{phone}/note` | готово | [clients/client-note.md](04-features/clients/client-note.md) |

### Отзывы

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| REV-01 | Отзывы и рейтинг на публичной странице | API + UI | `GET /api/public/masters/{slug}/reviews`; блок отзывов в `GET /api/public/masters/{slug}` | готово | [reviews/public-reviews.md](04-features/reviews/public-reviews.md) |
| REV-02 | Отзыв клиента | API + UI | `POST /api/public/bookings/{token}/review`; `ReviewForm` на `/b/:token` | готово | [reviews/leave-review.md](04-features/reviews/leave-review.md) |
| REV-03 | Ответ мастера и скрытие отзыва | API + UI | `GET /api/master/reviews`, `PATCH /api/master/reviews/{id}`; экран `/reviews` | готово | [reviews/moderate-reviews.md](04-features/reviews/moderate-reviews.md) |

### Фото работ

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| PHO-01 | Загрузка фото | API + UI | `POST /api/master/photos`; экран `/photos` | готово | [photos/upload-photo.md](04-features/photos/upload-photo.md) |
| PHO-02 | Список, порядок и удаление фото | API + UI | `GET /api/master/photos`, `PUT /api/master/photos/order`, `DELETE /api/master/photos/{id}` | готово | [photos/manage-photos.md](04-features/photos/manage-photos.md) |
| PHO-03 | Отдача фото | API | `GET /api/public/photos/{key...}` | готово | [photos/serve-photo.md](04-features/photos/serve-photo.md) |

### Чат по записи

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| CHT-01 | Чат клиента | API + UI | `GET`, `POST /api/public/bookings/{token}/messages`; `Chat` на `/b/:token` | готово | [chat/client-chat.md](04-features/chat/client-chat.md) |
| CHT-02 | Чат мастера, список диалогов, непрочитанные | API + UI | `GET /api/master/chats`, `GET`, `POST /api/master/bookings/{id}/messages`; экраны `/messages`, `/messages/:id` | готово | [chat/master-chat.md](04-features/chat/master-chat.md) |

### Telegram

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| TG-01 | Работа бота: опрос и команды | Фон + бот | `telegram.Poll` в `main.go`; `Notifier.HandleUpdate` | готово | [telegram/bot.md](04-features/telegram/bot.md) |
| TG-02 | Привязка Telegram мастера | API + бот + UI | `GET`, `POST /api/master/telegram/link`, `DELETE /api/master/telegram`; `/start m_<код>` | готово | [telegram/master-link.md](04-features/telegram/master-link.md) |
| TG-03 | Привязка записи клиента к Telegram | Бот + UI | `/start b_<токен>`; кнопка на `/b/:token` | готово | [telegram/booking-link.md](04-features/telegram/booking-link.md) |
| TG-04 | Уведомления о событиях записи и сообщениях | Фон | `Notifier.Notify`, `Notifier.NotifyMessage` | готово | [telegram/event-notifications.md](04-features/telegram/event-notifications.md) |
| TG-05 | Напоминания за 24 и 2 часа | Фон | `notify.Reminders` → `SendReminders` | готово | [telegram/reminders.md](04-features/telegram/reminders.md) |

### Кабинет клиента

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| ACC-01 | Вход клиента через Telegram | API + бот + UI | `POST /api/client/login`, `POST /api/client/login/check`; `/start l_<код>` и контакт | готово | [client-account/telegram-login.md](04-features/client-account/telegram-login.md) |
| ACC-02 | «Мои записи» и выход | API + UI | `GET /api/client/me`, `GET /api/client/bookings`, `POST /api/client/logout`; экран `/my` | готово | [client-account/my-bookings.md](04-features/client-account/my-bookings.md) |

### Публичная страница

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| PUB-01 | Публичная страница мастера | API + UI | `GET /api/public/masters/{slug}`; экран `/:slug` | готово | [public-page/master-page.md](04-features/public-page/master-page.md) |
| PUB-02 | Превью ссылки и маршрутизация страниц | API + nginx | `GET /api/public/pages/{slug}`; `frontend/nginx.conf`, порт 80 | готово | [public-page/link-preview.md](04-features/public-page/link-preview.md) |

### Кабинет мастера (экраны)

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| CAB-01 | Каркас кабинета: вход, навигация, онбординг, счётчик непрочитанных | UI | `CabinetLayout` | готово | [cabinet/layout.md](04-features/cabinet/layout.md) |
| CAB-02 | Экран «Сегодня» | UI | `/`, `TodayPage` | готово | [cabinet/today.md](04-features/cabinet/today.md) |
| CAB-03 | Календарь и карточка записи | UI | `/calendar`, `CalendarPage`, `WeekView`, `BookingSheet` | готово | [cabinet/calendar.md](04-features/cabinet/calendar.md) |
| CAB-04 | Ссылка, QR-код и шаги настройки | UI | `/share`, `SharePage`, `qr.ts`, `SetupCard` | готово | [cabinet/share-and-setup.md](04-features/cabinet/share-and-setup.md) |

### Платформа

| ID | Функция | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| PLT-01 | Языки интерфейса и сообщений об ошибках | API + UI | `i18n.FromRequest`; `frontend/web/src/i18n.ts` | готово | [platform/languages.md](04-features/platform/languages.md) |
| PLT-02 | Тема и установка как приложение (PWA) | UI | `theme.ts`; `vite-plugin-pwa` в `vite.config.ts` | готово | [platform/theme-and-pwa.md](04-features/platform/theme-and-pwa.md) |
| PLT-03 | Лендинги kaikio.com и kaikio.com/pro | Статика | `frontend/landing/` | готово | [platform/landings.md](04-features/platform/landings.md) |

### Инфраструктура

Эти пункты не являются функциями продукта. Они описаны разделом в документе, карточка им не нужна.

| ID | Пункт | Категория | Точка входа | Статус | Описание |
|---|---|---|---|---|---|
| INF-01 | Миграции и их запуск | Данные | `db.RunMigrations` в `main.go` | описано в документе | [03-data/schema.md](03-data/schema.md), раздел «Миграции» |
| INF-02 | Проверка живости | API | `GET /health` | описано в документе | [08-operations.md](08-operations.md), раздел «Проверка живости» |
| INF-03 | Журнал запросов и перехват паники | Middleware | `middleware.Log` | описано в документе | [08-operations.md](08-operations.md), раздел «Журналы» |
| INF-04 | Ограничение частоты запросов | Middleware | `internal/ratelimit` | описано в документе | [09-security-reliability.md](09-security-reliability.md), раздел «Ограничение частоты» |
| INF-05 | Отправка почты | Фон | `mail.Resend`, `mail.Log` | описано в документе | [08-operations.md](08-operations.md), раздел «Почта» |
| INF-06 | Конфигурация через переменные окружения | Конфиг | `config.Load` | описано в документе | [08-operations.md](08-operations.md), раздел «Конфигурация» |
| INF-07 | Развёртывание: compose, nginx, Cloudflare Tunnel | Инфраструктура | `docker-compose.yml`, `docker-compose.staging.yml`, `frontend/nginx.conf` | описано в документе | [08-operations.md](08-operations.md), раздел «Развёртывание» |
| INF-08 | CI | Инфраструктура | `.github/workflows/ci.yml` | описано в документе | [10-testing.md](10-testing.md), раздел «CI» |
| INF-09 | Остановка сервера | Фон | `main.go`, `srv.Shutdown`, `notify.Wait` | описано в документе | [08-operations.md](08-operations.md), раздел «Запуск и остановка» |
| INF-10 | Таблицы бизнеса: участники, сотрудники, клиенты (этап expand) | Данные | миграция `0017` | описано в документе | [03-data/decisions.md](03-data/decisions.md), решения 9 и 10 |

### Найденные пробелы

Эти функции ожидаемы для продукта, но в коде их нет или они неполные. Подробно в `07-gaps.md`.

| ID | Пункт | Категория | Где видно | Статус | Описание |
|---|---|---|---|---|---|
| GAP-01 | Удаление аккаунта и данных | Отсутствует | нет маршрута; `ON DELETE CASCADE` от `users` | пробел | [07-gaps.md](07-gaps.md) |
| GAP-02 | Настройка горизонта, минимального срока и часового пояса | Отсутствует | колонки `booking_horizon_days`, `min_notice_min`, `timezone` не меняются через API | пробел | [07-gaps.md](07-gaps.md) |
| GAP-03 | Просмотр истории записи | Отсутствует | `booking_events` только пишется | пробел | [07-gaps.md](07-gaps.md) |
| GAP-04 | Управление сотрудниками и ролями | Отсутствует | таблицы `staff`, `business_members` без API | пробел | [07-gaps.md](07-gaps.md) |
| GAP-05 | Резервные копии | Отсутствует | в репозитории нет скриптов | пробел | [07-gaps.md](07-gaps.md) |
| GAP-06 | Администрирование платформы | Отсутствует | нет роли и маршрутов администратора | пробел | [07-gaps.md](07-gaps.md) |
| GAP-07 | Мониторинг и сбор ошибок | Отсутствует | нет внешнего мониторинга и сбора ошибок | пробел | [07-gaps.md](07-gaps.md) |
| GAP-08 | Согласие на обработку данных | Отсутствует | нет согласия и политики в интерфейсе записи | пробел | [07-gaps.md](07-gaps.md) |

## Итог сверки

Сверка сделана 25.10.2026 по коду ветки `stage` на коммите `fbc3899`.

| Что | Результат |
|---|---|
| Пункты инвентаря | 69: 51 «готово», 10 «описано в документе», 8 «пробел», 0 «не начато» |
| Разделы `04-features/` | 14, в каждом `README.md`; 51 карточка |
| HTTP-маршруты | 56 из 56 в `cmd/server/main.go` описаны в карточках или в `08-operations.md` |
| Маршруты SPA | все пути из `frontend/web/src/main.tsx` описаны в карточках или в `02-architecture.md` |
| Таблицы базы | 19 из 19 из миграций описаны в [03-data/schema.md](03-data/schema.md) |
| Реестр находок | [07-gaps.md](07-gaps.md): 8 GAP, 45 DEF, 5 DOC, 11 UNC; [09-security-reliability.md](09-security-reliability.md): 13 SEC, 4 REL |

## Порядок работы

1. Инвентарь (этот файл).
2. `02-architecture.md`, `03-data/`, `05-implementation-map.md`.
3. Карточки `04-features/`.
4. `01-overview.md`, `06-scaling.md`, `08-operations.md`, `09-security-reliability.md`, `10-testing.md`.
5. Сверка инвентаря и `07-gaps.md`.

Все разделы написаны. Незакрытых пунктов нет.
