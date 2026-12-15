# CHT-01. Чат клиента

## 1. Назначение

Клиент задаёт мастеру вопрос по своей записи (например, «можно с дочкой?») прямо со страницы записи и видит ответ там же или в Telegram.

## 2. Доступ и условия вызова

- Знание `cancel_token`.
- Статус записи не проверяется.
- Отправка: не больше 10 сообщений в минуту от клиента по одной записи.

## 3. Точки входа

- API: `GET /api/public/bookings/{token}/messages`; `POST /api/public/bookings/{token}/messages`, тело `{"body"}`.
- UI: блок `BookingChat` на `/b/:token` (`pages/book/DonePage.tsx`), компонент `ChatThread`. Ctrl или Cmd + Enter отправляет, Enter переносит строку.

## 4. Сценарий выполнения

Чтение (`PublicHandler.ListMessages`):

1. `bookingIDByToken`: нет записи, 404 `booking_not_found`.
2. `messages(…, reader = "client")`: `UPDATE booking_messages SET read_at = now()` для непрочитанных сообщений мастера; затем все сообщения записи по `id`.
3. 200 со списком `{"id", "author", "body", "created_at", "read_at"}`.

Отправка (`PublicHandler.SendMessage`):

1. Запись по токену.
2. `addMessage`: разбор тела (иначе 400 `invalid_body`); текст обрезается; пустой или длиннее 1000 символов — 400 `message_invalid`.
3. Лимит `client:<booking_id>`: превышение — 429 `too_many_attempts`.
4. Вставка с `author = 'client'`.
5. `NotifyMessage`: если у мастера привязан Telegram, ему уходит карточка (клиент, услуга, время), текст и ссылка `AppURL/messages/<id>`.
6. 201 с сообщением.

Фронтенд опрашивает список каждые 15 секунд (`refetchInterval: 15_000`) и после отправки сбрасывает кэш `["client-messages", token]`.

## 5. Реализация

- `PublicHandler.ListMessages`, `PublicHandler.SendMessage`, `bookingIDByToken`, `messages`, `addMessage`, `maxChatMessage`, `chatSender` в `backend/internal/handlers/chat.go`; `limited` в `handlers/auth.go`.
- `Notifier.NotifyMessage` в `handlers/notify.go:149`.
- Фронтенд: `BookingChat` в `DonePage.tsx`, `ChatThread` в `components/Chat.tsx`; `api.clientMessages`, `api.sendClientMessage`.

## 6. Работа с данными

- Пишет `booking_messages` (вставка; `read_at` у сообщений мастера при чтении).
- Читает `bookings` (поиск по токену), `booking_messages`.

## 7. Зависимости и побочные эффекты

- Уведомление мастеру ([TG-04](../telegram/event-notifications.md)); горутина без ожидания, при остановке сервера может не успеть ([02-architecture.md](../../02-architecture.md)).
- Сообщения клиента учитываются в счётчике непрочитанных мастера ([CHT-02](master-chat.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Неизвестный токен | 404 `booking_not_found` |
| Тело не JSON | 400 `invalid_body` |
| Пустое или длиннее 1000 | 400 `message_invalid` |
| Больше 10 сообщений в минуту | 429 `too_many_attempts` |

- **Факт.** Простое чтение (`GET`) меняет данные: ставит «прочитано» сообщениям мастера. Предзагрузка ссылки мессенджером или ботом, если она запросит API, отметит сообщения прочитанными. Сама страница `/b/<token>` — это SPA, и API она вызывает только из браузера (**вывод**).
- **Факт.** Лимит считается на запись, а не на IP: несколько записей дают несколько окон.
- **Факт.** Сообщения не экранируются на сервере. Во фронтенде текст выводится как текст React, без HTML (**вывод** из `ChatThread`: нет `dangerouslySetInnerHTML`, поиск по `frontend/web/src`).

## 9. Тестирование

- `TestChat` (`internal/handlers/chat_test.go`): сообщение клиента с обрезкой; пустое и длинное отклоняются; неизвестный токен 404; клиент читает ответ мастера; оба уведомления в Telegram при подключённом боте.
- e2e `chat.spec.ts`: клиент спрашивает, мастер видит и отвечает, клиент читает.
- Не найдено тестов на 429 в чате.

## 10. Расширение и безопасное изменение

- Мгновенная доставка потребует SSE или WebSocket и общей шины событий, если серверов станет больше одного ([06-scaling.md](../../06-scaling.md)).
- Если появится чат без записи, понадобится другая привязка, чем `booking_id`, и другая проверка доступа, чем токен записи.
