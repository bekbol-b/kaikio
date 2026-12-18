# Telegram

## Назначение и границы

Раздел описывает бота Kaikio: как сервер получает сообщения боту, как мастер и клиент привязывают свои чаты, какие уведомления уходят о событиях записи и сообщениях чата и как работают напоминания клиенту. Вход клиента через Telegram использует того же бота и описан в [client-account/telegram-login.md](../client-account/telegram-login.md).

Почему Telegram, а не SMS или WhatsApp Business API, и почему long polling, а не webhook: [ADR 0009](../../../adr/0009-telegram-bot.md). ADR прямо говорит, что чат привязывается к записи, а не к телефону, и номер клиента не проверяется.

## Функции

| ID | Функция | Карточка |
|---|---|---|
| TG-01 | Работа бота: опрос и команды | [bot.md](bot.md) |
| TG-02 | Привязка Telegram мастера | [master-link.md](master-link.md) |
| TG-03 | Привязка записи клиента к Telegram | [booking-link.md](booking-link.md) |
| TG-04 | Уведомления о событиях записи и сообщениях | [event-notifications.md](event-notifications.md) |
| TG-05 | Напоминания за 24 и 2 часа | [reminders.md](reminders.md) |

## Общий поток

```mermaid
flowchart TB
  subgraph proc[Процесс Go API]
    Start["старт: StartUsername (getMe),<br/>до 5 попыток, ≤30 с"] --> Poll["Poll: getUpdates, timeout 50 с"]
    Poll --> HU["Notifier.HandleUpdate"]
    H["обработчики записей и чата"] --> N["Notify / NotifyMessage<br/>(горутина, 20 с)"]
    T["Reminders: тикер 1 мин"] --> SR["SendReminders"]
  end
  HU -- "/start m_код" --> MC[(masters.telegram_chat_id)]
  HU -- "/start b_токен" --> BC[(bookings.telegram_chat_id)]
  HU -- "/start l_код, контакт" --> CL[(client_logins)]
  HU -- "/stop" --> MC & BC
  N --> API[(api.telegram.org sendMessage)]
  SR -- "UPDATE … reminded_* RETURNING" --> BC
  SR --> API
  Poll <--> API
```

## Зависимости

- `backend/internal/telegram/telegram.go`: `Bot`, `Client` (HTTP к Bot API), `Poll`, `StartUsername`, `Log`, `ShareContact`, `NoKeyboard`.
- `backend/internal/handlers/notify.go`: `Notifier` (события, команды, напоминания, привязка мастера); `notify_texts.go`: тексты бота на `ru`, `ky`, `en`, `relDay`, `fmtWhen`, `lineJoin`.
- Запуск в `backend/cmd/server/main.go`.
- Конфигурация: `TELEGRAM_BOT_TOKEN`, `PUBLIC_URL`, `APP_URL` ([08-operations.md](../../08-operations.md)).
- Таблицы: `masters.telegram_chat_id`, `masters.telegram_link_code`, `bookings.telegram_chat_id`, `bookings.reminded_*`: [03-data/schema.md](../../03-data/schema.md).

## Вне раздела

- SMS, WhatsApp API, e-mail клиентам: в коде нет.
- Кнопки в сообщениях (inline keyboard) и действия из Telegram (отменить, подтвердить): нет, сообщения содержат ссылки.
- Webhook: не используется.

## Технические ограничения

- **Факт.** Опрашивать бота может только один процесс (комментарий к `Poll`). Прод и стейджинг должны иметь разных ботов; второй сервер с тем же токеном будет конфликтовать.
- **Факт.** Без `TELEGRAM_BOT_TOKEN` или при неудачном старте бота вместо клиента стоит `telegram.Log`: сообщения пишутся в лог, а не отправляются. Опрос не запускается, кнопки привязки в интерфейсе скрыты (пустой `telegram_bot`).
- **Факт.** Все отправки — без повторов. Ошибка Telegram (сеть, 429, бот заблокирован) только пишется в лог.
- **Факт.** Тексты содержат ссылки на страницу записи с токеном (`/b/<token>`). В режиме `telegram.Log` эти ссылки попадают в лог сервера.
