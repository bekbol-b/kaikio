# Кабинет клиента

## Назначение и границы

Раздел описывает вход клиента без пароля через Telegram-бота и страницу «Мои записи» (`kaikio.com/my`) со всеми записями этого телефона у всех мастеров. Решение и его причины: [ADR 0010](../../../adr/0010-client-login-telegram.md).

Страница отдельной записи по ссылке описана в [booking/client-booking-page.md](../booking/client-booking-page.md). Бот и его команды описаны в [telegram/bot.md](../telegram/bot.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| ACC-01 | Вход клиента через Telegram | [telegram-login.md](telegram-login.md) |
| ACC-02 | «Мои записи» и выход | [my-bookings.md](my-bookings.md) |

## Общий поток

```mermaid
sequenceDiagram
  participant B as Браузер /my
  participant API as Go API
  participant DB as client_logins / client_sessions
  participant T as Telegram-бот
  B->>API: POST /api/client/login
  API->>DB: удалить старые попытки и сессии; INSERT (code, secret_hash)
  API-->>B: code, secret, url t.me/бот?start=l_code
  B->>T: пользователь открывает ссылку: /start l_code
  T->>API: getUpdates
  API->>DB: client_logins.chat_id = чат
  API-->>T: «Поделиться номером» (кнопка контакта)
  T->>API: контакт (свой, user_id = from.id)
  API->>DB: phone = нормализованный номер, confirmed_at = now()
  loop каждые 2 с
    B->>API: POST /api/client/login/check (code, secret)
    API-->>B: 202, пока номер не получен
  end
  API->>DB: удалить попытку, INSERT client_sessions (token_hash, phone, chat_id, +90 дней)
  API-->>B: 200 token, phone
  B->>API: GET /api/client/bookings (X-Client-Token)
```

## Зависимости

- `backend/internal/handlers/client_account.go`: константы, обработчики, `session`, `requireSession`, `sessionChat`, сторона бота (`startClientLogin`, `confirmClientLogin`).
- `auth.NewResetToken`, `auth.HashResetToken` (`backend/internal/auth/auth.go`): 32 случайных байта, хранится SHA-256.
- `ratelimit.ClientIP`, лимитер `clientLoginIP`.
- Таблицы `client_logins`, `client_sessions`, `bookings`, `masters`: [03-data/schema.md](../../03-data/schema.md).
- Фронтенд: `pages/book/MyPage.tsx`; `getClientToken`, `setClientToken` и заголовок `X-Client-Token` в `api.ts`.

## Вне раздела

- Регистрация клиента с паролем или e-mail: нет.
- Профиль клиента (имя, язык, настройки уведомлений): нет. Имя берётся из последней записи.
- Управление сессиями (список устройств, выход везде): нет.

## Технические ограничения

- **Факт.** Без бота вход недоступен: 503 `telegram_unavailable`, страница показывает пояснение.
- **Факт.** Сессия привязана к телефону. Видны все записи с этим `client_phone` у всех мастеров, вместе с токенами страниц записей, то есть с правом их отменять и переносить.
- **Факт.** Токен сессии хранится в `localStorage` браузера (`kaikio_client_session`) и уходит заголовком, не cookie (комментарий в коде: чтобы чужие сайты не могли делать запросы от имени клиента).
- **Факт.** Чистка просроченных попыток и сессий идёт только при новом входе (`StartClientLogin`). Отдельной фоновой задачи нет.
