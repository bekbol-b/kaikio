# AUTH-04. Смена пароля

## 1. Назначение

Мастер меняет пароль, зная текущий. Все другие устройства выходят из аккаунта, текущее получает новый токен.

## 2. Доступ и условия вызова

- JWT ([AUTH-03](session.md)).
- Нужен текущий пароль.
- Лимит `accountUser`: 10 запросов за 15 минут на пользователя. Общий для смены пароля и смены email.

## 3. Точки входа

- API: `POST /api/me/password`, тело `{"current_password", "new_password"}`.
- UI: `/account` (`pages/cabinet/AccountPage.tsx`), форма `PasswordForm`.

## 4. Сценарий выполнения

1. Разбор тела.
2. `currentUser`: проверка лимита, загрузка пользователя, сравнение текущего пароля. Неверный: 400 `current_password_wrong`.
3. `auth.ValidatePassword` для нового пароля с email пользователя. Правила в [AUTH-01](register.md).
4. `setPassword` в одной транзакции:
   - `UPDATE users SET password_hash, token_version = token_version + 1`;
   - все открытые `password_resets` пользователя помечаются использованными;
   - все открытые `email_changes` пользователя помечаются использованными.
5. Ответ 200 `{"token", "user"}` с новой версией токена.
6. Фронтенд кладёт новый токен (`useSignedIn`) и показывает «Пароль изменён».

## 5. Реализация

- `AuthHandler.ChangePassword`, `currentUser`, `setPassword`: `backend/internal/handlers/auth.go:252`, `:225`, `:280`.
- Фронтенд: `PasswordForm`, `useSignedIn` в `AccountPage.tsx`; `api.changePassword`.

## 6. Работа с данными

- Пишет: `users.password_hash`, `users.token_version`, `password_resets.used_at`, `email_changes.used_at`.
- Транзакция: да, `READ COMMITTED`.

## 7. Зависимости и побочные эффекты

- Все токены, выданные раньше, перестают работать ([AUTH-03](session.md)).
- Начатая смена email отменяется: ссылка из письма станет недействительной ([AUTH-05](change-email.md)).
- Письмо о смене пароля не отправляется.

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Неверный текущий пароль | 400 `current_password_wrong` |
| Слабый новый пароль | 400 с кодом правила |
| Больше 10 запросов за 15 минут | 429 `too_many_attempts` |
| Пользователь не найден или ошибка базы | 500 `internal` |

- **Факт.** Лимит `accountUser` считает и удачные попытки, потому что используется `Allow`, а не `Check`/`Fail`.
- **Факт.** Новый пароль может совпадать со старым: проверки нет.

## 9. Тестирование

- `TestAccountSecurity` (`internal/handlers/account_test.go`): нужен текущий пароль, текущее устройство остаётся в аккаунте, другие выходят, смена пароля отменяет начатую смену email.

## 10. Расширение и безопасное изменение

- Уведомление о смене пароля на email можно добавить через `sendLater` по образцу `mail.EmailChanged`.
- При переносе в пакет области `account` (план [ADR 0011](../../../adr/0011-backend-layers.md)) транзакцию `setPassword` нужно сохранить целиком: гашение ссылок и рост версии должны происходить вместе со сменой хеша.
