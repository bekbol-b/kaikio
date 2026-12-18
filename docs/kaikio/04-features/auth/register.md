# AUTH-01. Регистрация мастера

## 1. Назначение

Создаёт аккаунт мастера по email и паролю и сразу выдаёт токен входа. После регистрации мастер попадает в кабинет, где заполняет профиль ([PRF-01](../profile/master-profile.md)).

## 2. Доступ и условия вызова

- Без аутентификации.
- Лимит: 10 запросов в минуту с одного IP (`registerIP`). При превышении 429 `too_many_attempts` и заголовок `Retry-After`.

## 3. Точки входа

- API: `POST /api/register`, тело `{"email", "password", "locale"}`.
- UI: `/login?mode=register` (`pages/LoginPage.tsx`), вкладка «Регистрация». На неё ведут кнопки «Создать страницу» с лендинга `/pro` (`frontend/landing/pro/index.html`, атрибут `data-app="/login?mode=register"`).

## 4. Сценарий выполнения

1. Проверка лимита по IP.
2. Разбор тела (`httpx.Decode`, до 1 МБ). Ошибка разбора: 400 `invalid_body`.
3. Email приводится к нижнему регистру и обрезается (`normalizeEmail`), затем проверяется `validEmail`: есть `@`, непустая локальная часть, точка в домене, длина до 254, нет пробелов и символов `<>,;`. Иначе 400 `email_invalid`.
4. Пароль проверяет `auth.ValidatePassword` (правила ниже). Ошибка: 400 с кодом причины.
5. Если `locale` не из `ky`, `ru`, `en`, берётся язык запроса (`i18n.FromRequest`).
6. Пароль хешируется bcrypt.
7. `INSERT INTO users … RETURNING`. Нарушение уникальности email: 409 `email_taken`.
8. Ответ 201 `{"token", "user"}`.
9. Фронтенд сохраняет токен, очищает кэш запросов и переходит на `/`.

Правила пароля (`internal/auth/password.go`):

| Код | Условие |
|---|---|
| `password_short` | меньше 8 символов |
| `password_long` | больше 72 байт (предел bcrypt) |
| `password_like_email` | пароль равен email или содержит локальную часть email длиной от 4 символов |
| `password_common` | из встроенного списка (99 паролей, включая русскую раскладку и местные слова), один повторяющийся символ или последовательность вроде `12345678`, `abcdefgh` |

## 5. Реализация

- Обработчик: `AuthHandler.Register`, `backend/internal/handlers/auth.go:103`.
- Правила пароля: `ValidatePassword`, `isCommon`, `commonPasswords` в `backend/internal/auth/password.go`.
- Хеширование и токен: `HashPassword`, `GenerateToken` в `backend/internal/auth/auth.go`.
- Фронтенд: `LoginPage` (`frontend/web/src/pages/LoginPage.tsx`), `api.register` и `setToken` (`api.ts`).

## 6. Работа с данными

- Пишет: `users` (`email`, `password_hash`, `locale`). Остальные поля по умолчанию.
- Читает: ничего, уникальность проверяет база.
- Транзакция не нужна: один `INSERT`.

## 7. Зависимости и побочные эффекты

- Писем не отправляет: подтверждения email при регистрации нет.
- Профиль мастера не создаётся. Пока его нет, кабинет показывает онбординг ([CAB-01](../cabinet/layout.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Тело не JSON или больше 1 МБ | 400 `invalid_body` |
| Неверный email | 400 `email_invalid` |
| Слабый пароль | 400 `password_short`, `password_long`, `password_like_email`, `password_common` |
| Email занят | 409 `email_taken` |
| Больше 10 попыток в минуту с IP | 429 `too_many_attempts` |
| Ошибка базы | 500 `internal`, ошибка в журнале |

- **Факт.** Ответ `email_taken` позволяет узнать, зарегистрирован ли email. Восстановление пароля, наоборот, это скрывает ([AUTH-06](password-reset.md)).
- **Факт.** Email не подтверждается. Можно зарегистрировать чужой адрес, и тогда настоящий владелец не сможет зарегистрироваться, пока не восстановит пароль через письмо.
- **Факт.** Уникальность в базе чувствительна к регистру, но код всегда приводит email к нижнему регистру ([03-data/schema.md](../../03-data/schema.md), `users`).

## 9. Тестирование

- `TestValidatePassword`, `TestShortEmailNameIsNotBanned` (`internal/auth/password_test.go`): правила пароля.
- `TestAccountSecurity` (`internal/handlers/account_test.go`): отказ слабым паролям с кодом причины через HTTP.
- `TestBookingFlow` (`internal/handlers/booking_flow_test.go`): регистрация как первый шаг сценария.
- e2e: почти каждый сценарий регистрирует мастера через UI или API (`e2e/tests/*.spec.ts`).
- Не покрыто тестом: ответ 409 при регистрации на занятый email. Тесты проверяют 409 только при смене email (`account_test.go`, строки 157 и 163).
- Результаты прогона: [10-testing.md](../../10-testing.md).

## 10. Расширение и безопасное изменение

- Подтверждение email при регистрации можно построить на механизме `email_changes` и `mail.ConfirmEmail` ([AUTH-05](change-email.md)). Нужно решить, что мастер может делать до подтверждения.
- Смена правил пароля затронет и смену, и сброс пароля: все три пути вызывают `auth.ValidatePassword`. Фронтенд проверяет только `minLength=8`, остальное приходит кодом ошибки.
- Лимит по IP в памяти: при нескольких экземплярах API он делится на экземпляры ([06-scaling.md](../../06-scaling.md)).
- Если появится хранение email в исходном регистре, уникальность нужно перевести на `UNIQUE (lower(email))`, иначе появятся дубликаты.
