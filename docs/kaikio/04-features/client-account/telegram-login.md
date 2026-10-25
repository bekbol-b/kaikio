# ACC-01. Вход клиента через Telegram

## 1. Назначение

Клиент входит без пароля: открывает бота, делится своим номером, а Telegram подтверждает, что номер его. После этого браузер получает сессию на 90 дней.

## 2. Доступ и условия вызова

- Без аутентификации.
- Бот настроен (`BotName` не пустой), иначе 503 `telegram_unavailable`.
- Начало входа: не больше 20 запросов в минуту с одного IP (`clientLoginIP`).
- Попытка входа действует 10 минут (`clientLoginTTL`).

## 3. Точки входа

- API: `POST /api/client/login` (без тела); `POST /api/client/login/check`, тело `{"code", "secret"}`.
- Бот: `/start l_<код>`; сообщение с контактом.
- UI: `/my` (`pages/book/MyPage.tsx`), компонент `SignIn`. Ссылка на `/my` есть на странице записи, если бот настроен.

## 4. Сценарий выполнения

Браузер, начало (`StartClientLogin`):

1. Лимит по IP: 429 `too_many_attempts`.
2. Нет бота: 503.
3. Одним запросом удаляются попытки старше суток и просроченные сессии.
4. `code = newToken()` (48 hex), `secret, hash = auth.NewResetToken()` (64 hex и SHA-256).
5. `INSERT INTO client_logins (code, secret_hash)`.
6. 201 `{"code", "secret", "url": "https://t.me/<бот>?start=l_<code>"}`.

Страница `/my` начинает вход сразу при открытии, чтобы нажатие сразу открыло Telegram (комментарий в коде).

Бот (`HandleUpdate`):

1. `/start l_<code>` → `startClientLogin`: `UPDATE client_logins SET chat_id` для неподтверждённой попытки моложе 10 минут. Нет такой: `login_expired`. Есть: `login_share` с кнопкой «Поделиться номером» (`ShareContact`).
2. Контакт → `confirmClientLogin`:
   - контакт не свой (`contact.user_id ≠ from.id`) или нет отправителя: `login_not_own`;
   - номер не проходит `normalizePhone`: `login_expired`;
   - `UPDATE client_logins SET phone, confirmed_at = now() WHERE chat_id AND confirmed_at IS NULL AND моложе 10 минут`; нет строки: `login_expired`; иначе `login_done`.

Браузер, ожидание (`CheckClientLogin`), каждые 2 секунды после нажатия ссылки:

1. Транзакция; `SELECT phone, chat_id … WHERE code AND secret_hash AND моложе 10 минут FOR UPDATE`. Нет строки (истекла, неверный секрет, уже использована): 410 `login_expired`. Страница при 410 начинает новый вход.
2. Номер ещё не получен: 202 `{"status": "pending"}`.
3. Иначе: удаление попытки, `INSERT client_sessions (token_hash, phone, chat_id, expires_at = now + 90 дней)`, фиксация.
4. 200 `{"token", "phone"}`. Страница сохраняет токен в `localStorage`.

## 5. Реализация

- `StartClientLogin`, `CheckClientLogin`, `clientLoginTTL`, `clientSessionTTL`, `clientLoginIP` в `backend/internal/handlers/client_account.go:35`–`:107`; `startClientLogin`, `confirmClientLogin`, `reply` там же, с `:233`.
- Ветки контакта и `l_` в `Notifier.HandleUpdate` (`handlers/notify.go`).
- `telegram.ShareContact`, `telegram.NoKeyboard`.
- Фронтенд: `SignIn` в `MyPage.tsx` (`POLL_MS = 2000`); `api.startClientLogin`, `api.checkClientLogin`, `setClientToken`.

## 6. Работа с данными

- `client_logins`: вставка, `chat_id`, `phone`, `confirmed_at`, удаление.
- `client_sessions`: вставка; удаление просроченных.
- Транзакция с блокировкой строки попытки только в `CheckClientLogin`: сессия выдаётся один раз ([03-data/schema.md](../../03-data/schema.md), «Блокировки»).

## 7. Зависимости и побочные эффекты

- Чат из сессии используется при новой онлайн-записи с тем же телефоном: напоминания включаются сами ([BKG-01](../booking/online-booking.md), `sessionChat`).
- Имя и телефон из сессии подставляются в форму записи через `kaikio_client` ([ACC-02](my-bookings.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Больше 20 начал входа в минуту с IP | 429 `too_many_attempts` |
| Бот не настроен | 503 `telegram_unavailable` |
| Тело `check` не JSON | 400 `invalid_body` |
| Попытка истекла, неверный секрет, уже использована | 410 `login_expired` |
| Номер ещё не получен | 202 `pending` |

- **Факт.** Пересланный чужой контакт не принимается: проверка `user_id` (комментарий в коде).
- **Факт.** Контакт подтверждает все открытые попытки этого чата сразу (`WHERE chat_id`), а не одну.
- **Факт.** Номер из Telegram нормализуется так же, как при записи. Иностранный номер Telegram присылает без `+`, и он сохранится без `+`; записи, сделанные с `+`, сессия не найдёт (**вывод** из `normalizePhone` и сравнения `client_phone = phone`).
- **Факт.** `code` хранится открытым текстом, `secret` — хешем. Ссылку `t.me` с кодом без секрета использовать для получения сессии нельзя.
- **Факт.** Лимит частоты стоит только на начало входа; на `check` его нет. Секрет 256-битный.
- **Вывод.** Сессию получает браузер, который начал вход, а номер подтверждает тот, кто открыл ссылку в Telegram. Если кто-то начнёт вход и уговорит другого человека открыть ссылку и поделиться номером, он получит сессию на чужой номер и доступ ко всем записям этого номера. Бот предупреждает об этом в тексте `login_share` («Если вы сами не нажимали «Войти» на сайте, ничего не отправляйте»).

## 9. Тестирование

- `TestClientAccount` (`internal/handlers/client_account_test.go`): ссылка `l_`; ожидание 202; неверный секрет 410; чужой пересланный контакт не принимается, свой принимается; сессия выдаётся один раз (повтор 410).
- e2e `my.spec.ts`: без бота страница показывает пояснение вместо кнопки.
- Не найдено тестов на 429 и на истечение 10 минут.

## 10. Расширение и безопасное изменение

- Срок попытки и сессии — константы `clientLoginTTL`, `clientSessionTTL`; при изменении учитывать чистку в `StartClientLogin` (попытки старше суток).
- Если чистку вынести в фоновую задачу, удалить её из `StartClientLogin`, иначе удаление будет дублироваться.
- Вход по SMS потребует другой проверки номера; модель `client_logins` (код, секрет, подтверждённый телефон) подходит и для него (**вывод**).
