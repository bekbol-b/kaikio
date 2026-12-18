# Чат по записи

## Назначение и границы

Раздел описывает переписку клиента и мастера в рамках одной записи: клиент пишет со страницы записи, мастер отвечает из кабинета. Новое сообщение уходит другой стороне в Telegram, если она подключила бота.

Отправка сообщений в Telegram описана в [telegram/event-notifications.md](../telegram/event-notifications.md). Страница записи клиента описана в [booking/client-booking-page.md](../booking/client-booking-page.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| CHT-01 | Чат клиента | [client-chat.md](client-chat.md) |
| CHT-02 | Чат мастера, список диалогов, непрочитанные | [master-chat.md](master-chat.md) |

## Общий поток

```mermaid
sequenceDiagram
  participant C as Клиент /b/:token
  participant API as Go API
  participant DB as booking_messages
  participant TG as Telegram
  participant M as Мастер /messages/:id
  C->>API: POST /api/public/bookings/{token}/messages
  API->>DB: INSERT (author = client)
  API-->>TG: NotifyMessage: мастеру, если привязан чат
  M->>API: GET /api/master/bookings/{id}/messages (каждые 10 с)
  API->>DB: UPDATE read_at для сообщений клиента, затем SELECT
  M->>API: POST /api/master/bookings/{id}/messages
  API->>DB: INSERT (author = master)
  API-->>TG: NotifyMessage: клиенту, если привязан чат записи
  C->>API: GET …/messages (каждые 15 с)
  API->>DB: UPDATE read_at для сообщений мастера, затем SELECT
```

## Зависимости

- `backend/internal/handlers/chat.go`: `messages`, `addMessage`, `chatSender`, обработчики, `ListChats`. Отдельного пакета и `store/postgres` нет.
- `Notifier.NotifyMessage` (`handlers/notify.go`), тексты `chat_from_master`, `chat_from_client` (`handlers/notify_texts.go`).
- `internal/ratelimit`.
- Таблица `booking_messages`: [03-data/schema.md](../../03-data/schema.md).
- Фронтенд: `components/Chat.tsx` (`ChatThread`), `pages/book/DonePage.tsx` (`BookingChat`), `pages/cabinet/ChatsPage.tsx` (`ChatsPage`, `ChatPage`), счётчик в `CabinetLayout.tsx` (`useUnread`).

## Вне раздела

- Вложения, фото, голосовые: в коде нет.
- Удаление и правка сообщений: API нет.
- Чат без записи (вопрос до записи): в коде нет.
- Мгновенная доставка в браузер (WebSocket, SSE): нет, только опрос.

## Технические ограничения

- **Факт.** Доставка в интерфейс — опрос: страница записи каждые 15 секунд, открытый чат мастера каждые 10 секунд, список чатов и счётчик в меню каждые 30 секунд.
- **Факт.** Лимит: 10 сообщений в минуту на пару «автор, запись» (`chatSender`), в памяти процесса. Ответ при превышении 429 `too_many_attempts` с `Retry-After`.
- **Факт.** Отметка «прочитано» и выборка идут двумя запросами без транзакции ([03-data/schema.md](../../03-data/schema.md), «Без транзакций»).
- **Факт.** Чат открыт при любом статусе записи, в том числе после отмены и через месяцы после визита.
