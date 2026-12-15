# Пробелы, дефекты и неподтверждённое

Реестр всего, что найдено при описании кода и требует решения. Подробное описание каждого пункта живёт в документе по ссылке; здесь — короткая формулировка и место. Исключение — пробелы GAP: они описаны здесь, потому что карточки у отсутствующей функции нет.

Типы записей:

- **GAP** — функции нет или она неполная.
- **DEF** — дефект: код ведёт себя не так, как ожидает пользователь или как написано в комментарии или интерфейсе.
- **DOC** — документация проекта или комментарий в коде расходится с кодом.
- **UNC** — проверить по репозиторию нельзя.

Находки по безопасности и надёжности (SEC, REL) собраны в [09-security-reliability.md](09-security-reliability.md), раздел «Сводка находок», и здесь не повторяются.

## Пробелы

### GAP-01. Удаление аккаунта и данных

- **Факт.** Маршрутов удаления аккаунта, профиля мастера или клиента нет: в `cmd/server/main.go` есть только `DELETE` для услуг, выходных, фото и привязки Telegram.
- **Факт.** Схема готова к удалению каскадом от `users` ([03-data/decisions.md](03-data/decisions.md), решение 7), но вызвать его можно только вручную в базе. Файлы фото при этом не удалятся.
- **Факт.** Клиент не может удалить свои данные (имя, телефон, переписку) ни у одного мастера.
- **Вывод.** Мастер, который уходит с платформы, не может удалить ни аккаунт, ни базу клиентов; это затрагивает требования к персональным данным ([09-security-reliability.md](09-security-reliability.md), «Персональные данные»).
- **Рекомендация.** Мягкое удаление по ADR 0012 с отложенной очисткой, удаление файлов фото, отдельный путь для запроса клиента.

### GAP-02. Настройка горизонта, минимального срока и часового пояса

- **Факт.** `masters.booking_horizon_days`, `min_notice_min`, `timezone` есть в базе с проверками ([03-data/schema.md](03-data/schema.md), `masters`), но `PUT /api/master` их не принимает ([profile/master-profile.md](04-features/profile/master-profile.md)). Действуют значения по умолчанию: 30 дней, 60 минут, `Asia/Bishkek`.
- **Вывод.** Мастер не может принимать записи дальше чем на месяц или за полчаса до визита; мастер не из Бишкека получит неверное время.
- **Рекомендация.** Добавить поля в `profileRequest` и форму профиля. Смена пояса сдвигает рабочие часы ([03-data/decisions.md](03-data/decisions.md), решение 2) — интерфейс должен об этом предупреждать.

### GAP-03. Просмотр истории записи

- **Факт.** `booking_events` только пишется; маршрута чтения и экрана нет ([booking/booking-history.md](04-features/booking/booking-history.md)).
- **Факт.** Часть изменений мимо `booking.Service` в журнал не попадает (привязка Telegram, `/stop`, напоминания).
- **Рекомендация.** `GET /api/master/bookings/{id}/events` с проверкой владельца и блок истории в `BookingSheet`; индекс уже есть.

### GAP-04. Управление сотрудниками и ролями

- **Факт.** Таблицы `business_members` и `staff` созданы миграцией 0017 и заполняются при создании профиля, но не читаются: права в кабинете определяет `masters.user_id` ([03-data/decisions.md](03-data/decisions.md), решение 10).
- **Факт.** API и интерфейса для сотрудников, ролей, приглашений нет. Таблицы `businesses`, `staff_services`, `booking_items`, `outbox` из ADR 0013 не созданы; `customers` создана миграцией 0018, но код её не заполняет.
- **Рекомендация.** План в [06-scaling.md](06-scaling.md), рекомендация 5.2.

### GAP-05. Резервные копии

- **Факт.** В репозитории нет скриптов, задач и инструкций резервного копирования базы и фото ([08-operations.md](08-operations.md), «Резервные копии»). ADR 0004 требует ежедневный бэкап до пилота.
- **Рекомендация.** [06-scaling.md](06-scaling.md), рекомендация 1.1.

### GAP-06. Администрирование платформы

- **Факт.** Роли администратора, маршрутов модерации и просмотра мастеров нет ([01-overview.md](01-overview.md), «Роли»). Скрыть страницу нарушителя или заблокировать вход мастера можно только запросом в базе.
- **Рекомендация.** Отложить до пилота; на первое время — набор проверенных SQL-скриптов в `scripts/`.

### GAP-07. Мониторинг и сбор ошибок

- **Факт.** Внешнего мониторинга `/health`, сбора ошибок и метрик нет; ADR 0004 требует мониторинг и Sentry до пилота ([08-operations.md](08-operations.md), «Проверка живости»).
- **Рекомендация.** [06-scaling.md](06-scaling.md), рекомендация 1.3.

### GAP-08. Согласие на обработку данных

- **Факт.** В интерфейсе записи нет согласия на обработку персональных данных и ссылки на политику конфиденциальности ([09-security-reliability.md](09-security-reliability.md), «Персональные данные»).
- **Рекомендация.** Решение за владельцем продукта; технически — текст и ссылка на шаге подтверждения записи.

## Дефекты

| ID | Дефект | Где подробно |
|---|---|---|
| DEF-01 | Ручная запись принимается в прошлом, в выходной и вне рабочих часов | [booking/manual-booking.md](04-features/booking/manual-booking.md) |
| DEF-02 | Ручная запись получает язык мастера в `client_locale`: уведомления клиенту уйдут на языке мастера | [booking/manual-booking.md](04-features/booking/manual-booking.md) |
| DEF-03 | Перенос мастером не проверяет рабочие часы, выходные и прошлое; перенос на то же время пишет событие, шлёт уведомление и сбрасывает напоминания | [booking/move-by-master.md](04-features/booking/move-by-master.md) |
| DEF-04 | После начала визита отмена мастером в интерфейсе не передаёт сообщение клиенту, хотя API его принимает | [booking/status-by-master.md](04-features/booking/status-by-master.md) |
| DEF-05 | Перенос клиентом: интерфейс считает слоты по текущей длительности услуги, сервер — по снимку записи | [booking/reschedule-by-client.md](04-features/booking/reschedule-by-client.md) |
| DEF-06 | Перенос клиентом: интерфейс считает собственную запись занятой, сервер её исключает | [booking/reschedule-by-client.md](04-features/booking/reschedule-by-client.md) |
| DEF-07 | Запись на скрытую или удалённую услугу клиент не может перенести сам | [booking/reschedule-by-client.md](04-features/booking/reschedule-by-client.md) |
| DEF-08 | Иностранный номер без «+» сохраняется без «+»: один человек становится двумя клиентами; то же для номеров из Telegram | [booking/online-booking.md](04-features/booking/online-booking.md), [client-account/telegram-login.md](04-features/client-account/telegram-login.md) |
| DEF-09 | Если ответ на создание записи потерялся, повтор даёт 409, а ссылку на запись клиент не узнает | [booking/online-booking.md](04-features/booking/online-booking.md) |
| DEF-10 | Список записей мастера отдаёт `cancel_token` каждой записи и до 370 дней без страниц | [booking/master-bookings-list.md](04-features/booking/master-bookings-list.md) |
| DEF-11 | Запись, начавшаяся до `from`, не попадает в выборку календаря | [booking/master-bookings-list.md](04-features/booking/master-bookings-list.md) |
| DEF-12 | Отзыв доступен по прошедшей неотмеченной записи, в том числе если клиент не пришёл | [reviews/leave-review.md](04-features/reviews/leave-review.md) |
| DEF-13 | Скрытие отзыва убирает с публичной страницы и ответ мастера | [reviews/moderate-reviews.md](04-features/reviews/moderate-reviews.md) |
| DEF-14 | Клиент на странице записи видит скрытый отзыв целиком | [reviews/moderate-reviews.md](04-features/reviews/moderate-reviews.md) |
| DEF-15 | О новом отзыве мастер не получает уведомления | [reviews/leave-review.md](04-features/reviews/leave-review.md) |
| DEF-16 | Правило «визита» и окно 30 дней повторены в SQL, Go и фронтенде | [clients/clients-list.md](04-features/clients/clients-list.md) |
| DEF-17 | Клиент без визитов попадает в «новые», в «пропавшие» попасть не может | [clients/clients-list.md](04-features/clients/clients-list.md) |
| DEF-18 | Фото: файл может остаться без строки в базе (сбой между `Put` и вставкой) или после неудачного удаления; такие файлы и фото скрытого мастера отдаются по ключу | [photos/upload-photo.md](04-features/photos/upload-photo.md), [photos/serve-photo.md](04-features/photos/serve-photo.md) |
| DEF-19 | Чат: `GET` отмечает сообщения прочитанными; лимит на запись, а не на IP; список ограничен 100 диалогами | [chat/client-chat.md](04-features/chat/client-chat.md), [chat/master-chat.md](04-features/chat/master-chat.md) |
| DEF-20 | `/stop` в боте отключает чат у всех записей и у мастера сразу | [telegram/bot.md](04-features/telegram/bot.md) |
| DEF-21 | Ошибка отправки напоминания не снимает отметку: напоминание теряется; смена статуса сдвигает `updated_at` и может отменить напоминание | [telegram/reminders.md](04-features/telegram/reminders.md) |
| DEF-22 | Код привязки Telegram мастера без срока действия; один чат могут привязать несколько мастеров | [telegram/master-link.md](04-features/telegram/master-link.md) |
| DEF-23 | Выход клиента удаляет только текущую сессию; сессия не продлевается | [client-account/my-bookings.md](04-features/client-account/my-bookings.md) |
| DEF-24 | Превью ссылки: общая картинка `kaikio.com/og.png` даже на staging, только основной язык | [public-page/link-preview.md](04-features/public-page/link-preview.md) |
| DEF-25 | Ссылка 2ГИС всегда ищет в Бишкеке | [public-page/master-page.md](04-features/public-page/master-page.md) |
| DEF-26 | «Свободно» на странице мастера смотрит только первую услугу | [public-page/master-page.md](04-features/public-page/master-page.md) |
| DEF-27 | «Сегодня»: свободные окна по рабочим часам, а не по слотам; «Заработано» включает неотмеченные записи | [cabinet/today.md](04-features/cabinet/today.md) |
| DEF-28 | Календарь: прошедшие выходные не видны; лента телефона −30/+60 дней; удаление нескольких выходных без транзакции | [cabinet/calendar.md](04-features/cabinet/calendar.md) |
| DEF-29 | Отметка «поделился» хранится на одном устройстве; копирование из меню её не ставит; экран «Поделиться» не предупреждает о скрытой странице | [cabinet/share-and-setup.md](04-features/cabinet/share-and-setup.md), [cabinet/layout.md](04-features/cabinet/layout.md) |
| DEF-30 | На `app.kaikio.com` неизвестный путь открывается как страница мастера (`/:slug`) | [cabinet/layout.md](04-features/cabinet/layout.md) |
| DEF-31 | Вход по e-mail: десять неверных паролей блокируют вход мастера на 15 минут; время ответа выдаёт существование e-mail | [auth/login.md](04-features/auth/login.md) |
| DEF-32 | Регистрация не подтверждает e-mail: чужой адрес можно занять | [auth/register.md](04-features/auth/register.md) |
| DEF-33 | `ChangeEmail` гасит старые ссылки и создаёт новую без транзакции; лимит `accountUser` считает и удачные попытки | [auth/change-email.md](04-features/auth/change-email.md), [auth/change-password.md](04-features/auth/change-password.md) |
| DEF-34 | `Me` отвечает 404 на любую ошибку базы и не пишет её в журнал | [auth/session.md](04-features/auth/session.md) |
| DEF-35 | Длины имени, описаний, адреса, причины выходного ограничены только в формах, не на сервере | [profile/master-profile.md](04-features/profile/master-profile.md), [catalog/manage-services.md](04-features/catalog/manage-services.md), [schedule/time-off.md](04-features/schedule/time-off.md) |
| DEF-36 | `PUT /api/master` без поля `is_published` публикует страницу | [profile/master-profile.md](04-features/profile/master-profile.md) |
| DEF-37 | Выходные могут пересекаться с записями и между собой, принимаются в прошлом | [schedule/time-off.md](04-features/schedule/time-off.md) |
| DEF-38 | Форма графика поддерживает только цикл 2/2, сервер — от 1/1 до 14/14 | [schedule/working-hours.md](04-features/schedule/working-hours.md) |
| DEF-39 | Шаблон услуги берёт язык интерфейса, а не основной язык страницы, и заменяет все пять блоков | [catalog/service-templates.md](04-features/catalog/service-templates.md) |
| DEF-40 | Обещание лендинга «Свободные окна на одном экране» и «отменить в один тап» выполняется частично | [platform/landings.md](04-features/platform/landings.md) |
| DEF-41 | Три независимых языка мастера: смена языка интерфейса не меняет язык писем и Telegram; `users.locale` нельзя изменить | [platform/languages.md](04-features/platform/languages.md) |
| DEF-42 | `NotifyMessage` и письма не ждут при остановке процесса | [02-architecture.md](02-architecture.md), раздел 2 |
| DEF-43 | Проверка слота при записи и переносе читает базу вне транзакции; гонку закрывает только ограничение базы | [03-data/schema.md](03-data/schema.md), «Защита от двойной записи» |
| DEF-44 | `password_resets` и `email_changes` не очищаются; очистка `client_sessions` без индекса | [03-data/schema.md](03-data/schema.md), «Пределы роста» |
| DEF-45 | 20 предупреждений `oxlint` о вызове `Date` при отрисовке и `setState` в эффектах | [10-testing.md](10-testing.md) |

## Расхождения документации и кода

| ID | Где написано | Что в коде | Где подробно |
|---|---|---|---|
| DOC-01 | `docs/domain.md`, «Термины»: клиент хранится в `bookings.client_*`, аккаунта нет. Исправлено 2026-10-27: строки «Клиент» (`clients`) и «Клиентский профиль» (`customers`) | — | [01-overview.md](01-overview.md), «Словарь» |
| DOC-02 | комментарий `TellClient` в `BookingSheet.tsx`: «Kaikio пока не пишет клиентам» | клиент с привязанным Telegram получает уведомления | [telegram/event-notifications.md](04-features/telegram/event-notifications.md) |
| DOC-03 | комментарий к `Client.Name`: имя «из последней записи» | имя из `clients.name`, которое переписывает любая новая запись | [clients/clients-list.md](04-features/clients/clients-list.md) |
| DOC-04 | ADR 0004: до пилота обязательны VPS, бэкап, мониторинг, Sentry | ничего из этого в репозитории нет | GAP-05, GAP-07 |
| DOC-05 | `.env.staging.example` | нет строки `TELEGRAM_BOT_TOKEN`, хотя compose staging её читает | [08-operations.md](08-operations.md), «Конфигурация» |

## Неподтверждённое

Проверить по репозиторию нельзя. Нужны доступ к Mac, Cloudflare или внешним сервисам.

| ID | Что | Где упоминается |
|---|---|---|
| UNC-01 | Задан ли на проде собственный `JWT_SECRET` и пароль базы | [09-security-reliability.md](09-security-reliability.md) |
| UNC-02 | Настройки Cloudflare: маршруты туннеля, кэш, WAF, HTTPS и HSTS, перезапись `CF-Connecting-IP` | [02-architecture.md](02-architecture.md), [08-operations.md](08-operations.md), [09-security-reliability.md](09-security-reliability.md) |
| UNC-03 | Кэширует ли Cloudflare фото и `/assets/` | [photos/serve-photo.md](04-features/photos/serve-photo.md), [06-scaling.md](06-scaling.md) |
| UNC-04 | Характеристики Mac, объём данных и нагрузка в проде | [06-scaling.md](06-scaling.md) |
| UNC-05 | Ротация журналов Docker на Mac | [08-operations.md](08-operations.md) |
| UNC-06 | Настройки домена в Resend (SPF, DKIM) и лимиты тарифа | [08-operations.md](08-operations.md) |
| UNC-07 | Путь к рабочим копиям прода и staging на Mac, настройки сна | [08-operations.md](08-operations.md) |
| UNC-08 | Политика конфиденциальности вне репозитория | [09-security-reliability.md](09-security-reliability.md) |
| UNC-09 | Почему `cancel_token` и `telegram_link_code` не хешированы, почему каскадное удаление выбрано в 0002 | [03-data/decisions.md](03-data/decisions.md), решения 7 и 13 |
| UNC-10 | Когда будет удалена `client_notes` (шаг 3 ADR 0013) | [03-data/schema.md](03-data/schema.md), `client_notes` |
| UNC-11 | Ответ Telegram при одновременном опросе бота двумя процессами | [06-scaling.md](06-scaling.md), раздел A |

## Что не проверялось при написании документации

- e2e-тесты Playwright не запускались; `golangci-lint` и проверка `sqlc` не выполнены из-за среды ([10-testing.md](10-testing.md)).
- Работающие прод и staging не открывались: всё описано по коду ветки `stage`.
- Нагрузочных замеров не было: пределы в [06-scaling.md](06-scaling.md) — пределы кода и выводы.
- Поведение в браузерах, кроме собранного бандла, не проверялось.
