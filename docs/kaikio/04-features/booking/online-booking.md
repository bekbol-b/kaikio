# BKG-01. Онлайн-запись клиентом

## 1. Назначение

Клиент без регистрации записывается к мастеру на его странице: выбирает услугу, свободное время, вводит имя и телефон. Запись сразу подтверждена, отдельного подтверждения мастером нет. Клиент получает секретную ссылку на свою запись.

## 2. Доступ и условия вызова

- Без аутентификации.
- Мастер опубликован (`masterBySlug`, иначе 404 `master_not_found`), услуга активна (`Catalog.Get` с `onlyActive = true`, иначе 404 `service_not_found`).
- Время должно в точности совпасть со свободным слотом ([SCH-03](../schedule/slots.md)).
- Необязательно: заголовок `X-Client-Token` сессии клиента ([ACC-01](../client-account/telegram-login.md)). Если телефон сессии равен телефону записи, к записи сразу привязывается чат Telegram клиента.
- Лимитов частоты нет.

## 3. Точки входа

- API: `POST /api/public/masters/{slug}/bookings`, тело `{"service_id", "starts_at" (RFC 3339), "client_name", "client_phone", "client_note", "locale"}`.
- UI: `/:slug` (`pages/book/BookPage.tsx`) по шагам в адресе: `?service=<id>` (услуга), `&step=time` (`TimeStep`), `&step=confirm` (`ConfirmStep`). Кнопка «назад» телефона возвращает на шаг назад.

## 4. Сценарий выполнения

Сервер (`PublicHandler.CreateBooking`):

1. Мастер по `slug`.
2. Разбор тела, иначе 400 `invalid_body`. Имя и комментарий обрезаются по краям.
3. Проверки по порядку:
   - имя пустое или длиннее 100 символов: 400 `client_name_required`;
   - телефон не проходит `normalizePhone`: 400 `phone_invalid`;
   - комментарий длиннее 1000 символов: 400 `invalid_body`.
4. `locale` не из `ky`, `ru`, `en` заменяется языком запроса (`i18n.FromRequest`).
5. Услуга среди активных.
6. `sessionChat`: чат Telegram из сессии клиента при совпадении телефона.
7. `newToken()`: 24 случайных байта в hex.
8. `booking.Service.Create(ByClient, …)`:
   - `Slots.Fits` до транзакции; не подошло: `ErrSlotTaken`;
   - транзакция: `InsertBooking` (заодно создаёт или обновляет строку `clients`), событие `created` в `booking_events`, чтение записи.
9. `ErrSlotTaken` или нарушение `bookings_no_overlap`: 409 `slot_unavailable`.
10. Уведомление мастеру `evCreated` в очередь (TG-04).
11. 201 с записью и полями `cancel_token`, `master_name`, `master_slug`, `address`, `master_phone`, `timezone`, `telegram_bot`, `telegram` (привязан ли чат).

`normalizePhone` (`handlers/store.go`): убирает пробелы, дефисы и скобки; 9 цифр без `+` и не с нуля становятся `+996…`; 10 цифр с ведущим нулём становятся `+996` и 9 цифр; 12 цифр с `996` получают `+`. Номер с `+996` должен быть ровно 13 символов. Итог проверяется выражением `^\+?[0-9]{9,15}$`.

Фронтенд:

1. `MasterHome` и `ServiceView` показывают услуги. Язык страницы — язык мастера, если клиент не выбрал свой.
2. `TimeStep` показывает слоты на 14 дней.
3. `ConfirmStep` подставляет имя и телефон из `localStorage` (`kaikio_client`), комментарий открывается по кнопке.
4. Успех: имя и телефон сохраняются в `kaikio_client`, ответ кладётся в кэш `["client-booking", token]`, кэш слотов сбрасывается, переход на `/b/<token>` ([BKG-06](client-booking-page.md)) с заменой истории.
5. `slot_unavailable`: кэш слотов сбрасывается, клиент возвращается к выбору времени с сообщением.

## 5. Реализация

- Обработчик: `PublicHandler.CreateBooking` в `backend/internal/handlers/public.go:209`; `bookRequest`, `bookResponse` там же; `sessionChat` в `handlers/client_account.go:223`; `normalizePhone`, `newToken` в `handlers/store.go`.
- Правила: `booking.Service.Create` (`backend/internal/booking/service.go:116`).
- Хранилище: `BookingRepo.Insert`, `AddEvent`, `Get` (`backend/internal/store/postgres/booking.go`); запросы `InsertBooking`, `AddBookingEvent`, `GetBooking` (`queries/booking.sql`).
- Фронтенд: `BookPage.tsx`, `MasterHome.tsx`, `ServiceView.tsx`, `TimeStep.tsx`, `ConfirmStep.tsx`; `api.book`.

## 6. Работа с данными

- Пишет: `bookings` (статус `confirmed`, `source = 'online'`, снимок услуги, `staff_id` первой строки `staff` мастера, `client_locale`, `telegram_chat_id`), `clients` (`ON CONFLICT (master_id, phone)` обновляет имя), `booking_events` (`created`).
- Читает: `masters`, `services`, расписание через слоты, `client_sessions` (при `X-Client-Token`).
- Транзакция: вставка записи, клиента и события. Проверка слота вне её.
- Таблицы: [03-data/schema.md](../../03-data/schema.md).

## 7. Зависимости и побочные эффекты

- Слоты: [SCH-03](../schedule/slots.md).
- Уведомление мастеру в Telegram: [TG-04](../telegram/event-notifications.md). Если у мастера не привязан Telegram, уведомления нет.
- Запись сразу попадает в базу клиентов мастера ([CLI-01](../clients/clients-list.md)). Имя клиента в `clients` заменяется последним введённым.
- Напоминания клиенту: только если чат привязан ([TG-05](../telegram/reminders.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Мастер не найден или скрыт | 404 `master_not_found` |
| Тело не JSON или больше 1 МБ | 400 `invalid_body` |
| Пустое или длинное имя | 400 `client_name_required` |
| Неверный телефон | 400 `phone_invalid` |
| Комментарий длиннее 1000 | 400 `invalid_body` |
| Услуга не найдена или скрыта | 404 `service_not_found` |
| Время не слот или уже занято | 409 `slot_unavailable` |

- **Факт.** Нет защиты от массовых записей: ни лимита частоты, ни капчи, ни подтверждения телефона. Любой может занять всё свободное время мастера.
- **Факт.** Иностранный номер без `+` сохраняется без `+`. Тот же номер с `+` станет другим клиентом.
- **Факт.** Клиент может записаться дважды на разное время, проверки на повтор нет.
- **Факт.** Ответ уведомления не ждёт: ошибка Telegram не влияет на ответ клиенту.
- **Вывод.** Если ответ 201 потерялся в сети, клиент не узнает ссылку. Повтор запроса даст 409, потому что время уже занято его же записью. Восстановить ссылку можно через «Мои записи» (ACC-02), если клиент войдёт через Telegram.

## 9. Тестирование

- `TestBookingFlow` (`internal/handlers/booking_flow_test.go`): запись на первый свободный слот, повтор того же слота даёт 409, отмена клиентом освобождает слот.
- `TestCanChange`, `TestCanMove` (`internal/booking/booking_test.go`) косвенно.
- e2e `booking.spec.ts`: только открытие страницы мастера и показ слотов. Отправка формы записи через UI в e2e не проверяется. В `reschedule.spec.ts` и `desktop.spec.ts` запись создаётся через API.
- Не найдено тестов на `normalizePhone` с иностранными номерами и на `sessionChat` при записи.

## 10. Расширение и безопасное изменение

- Лимит частоты на этот маршрут можно добавить пакетом `internal/ratelimit` по образцу `handlers/auth.go`. Учитывать, что `ClientIP` доверяет заголовкам прокси ([09-security-reliability.md](../../09-security-reliability.md)).
- Подтверждение телефона (код в SMS или Telegram) потребует нового шага между `ConfirmStep` и созданием записи.
- Предоплата: запись придётся создавать в промежуточном статусе. Статус нужно добавить в `CHECK` таблицы, в `transitions` и в условие `bookings_no_overlap`, иначе неоплаченная запись не будет занимать время.
- Тест сервера в `booking_flow_test.go` собирает маршруты вручную. Новый маршрут нужно добавить и в `cmd/server/main.go`, и туда.
