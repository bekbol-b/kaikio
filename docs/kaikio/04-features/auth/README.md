# Аккаунт мастера

## Назначение и границы

Раздел описывает аккаунт мастера: регистрацию, вход, сессию, смену пароля и email, восстановление пароля. Аккаунт — строка `users`. Профиль мастера (имя, адрес страницы) — отдельная сущность, она описана в [profile](../profile/README.md).

Клиенты аккаунтов с паролем не имеют. Их вход через Telegram описан в [client-account](../client-account/README.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| AUTH-01 | Регистрация мастера | [register.md](register.md) |
| AUTH-02 | Вход мастера | [login.md](login.md) |
| AUTH-03 | Сессия мастера: токен, проверка версии, `/api/me`, выход | [session.md](session.md) |
| AUTH-04 | Смена пароля | [change-password.md](change-password.md) |
| AUTH-05 | Смена email с подтверждением | [change-email.md](change-email.md) |
| AUTH-06 | Восстановление пароля | [password-reset.md](password-reset.md) |

## Общий поток

Все функции раздела выдают или аннулируют JWT. Токен живёт 24 часа и несёт версию `ver`. Любая смена пароля или email увеличивает `users.token_version`, и все выданные раньше токены перестают проходить проверку.

```mermaid
flowchart TD
  R[POST /api/register] --> T[JWT: user_id, email, ver, exp 24 ч]
  L[POST /api/login] --> T
  RP[POST /api/password/reset] --> V[token_version + 1<br/>старые ссылки гаснут]
  CP[POST /api/me/password] --> V
  CE[POST /api/email/confirm] --> V
  V --> T
  T --> Q[Запрос в кабинет<br/>Authorization: Bearer]
  Q --> M{RequireAuth:<br/>подпись и срок верны?}
  M -- нет --> E1[401 token_invalid]
  M -- да --> D{ver = users.token_version?}
  D -- нет --> E1
  D -- да --> H[обработчик кабинета]
  E1 --> F[фронтенд стирает токен<br/>и открывает /login]
```

## Зависимости

- `internal/auth`: bcrypt (`DefaultCost`), JWT HS256, правила пароля, токены ссылок (32 случайных байта, в базе SHA-256).
- `internal/middleware/auth.go`: проверка токена.
- `internal/ratelimit`: лимиты попыток. Таблица лимитов в [09-security-reliability.md](../../09-security-reliability.md).
- `internal/mail`: письма со ссылками. Отправка описана в [08-operations.md](../../08-operations.md), раздел «Почта».
- Таблицы `users`, `password_resets`, `email_changes`: [03-data/schema.md](../../03-data/schema.md).
- Решения: [ADR 0007](../../../adr/0007-account-security.md).

## Вне раздела

- Удаление аккаунта: функции нет ([GAP-01](../../07-gaps.md)).
- Смена языка аккаунта `users.locale` после регистрации: API нет. Язык интерфейса хранится в браузере ([PLT-01](../platform/languages.md)).
- Двухфакторная аутентификация, вход через внешние сервисы, список активных сессий: в репозитории нет.
- Роли и несколько пользователей на один бизнес: таблица `business_members` есть, но не используется ([GAP-04](../../07-gaps.md)).

## Технические ограничения

- **Факт.** Срок JWT 24 часа, обновления токена нет. После истечения мастер снова вводит пароль.
- **Факт.** Токен хранится в `localStorage` (`kaikio_token`), а не в cookie.
- **Факт.** Каждый запрос кабинета делает один `SELECT token_version FROM users WHERE id = $1`.
- **Факт.** Лимиты попыток живут в памяти процесса и сбрасываются при перезапуске.
- **Факт.** Если `JWT_SECRET` не задан, используется значение по умолчанию из `config.go`. В staging-compose переменная обязательна, в прод-compose нет ([09-security-reliability.md](../../09-security-reliability.md)).
