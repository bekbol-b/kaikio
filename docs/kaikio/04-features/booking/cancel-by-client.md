# BKG-07. Отмена записи клиентом

## 1. Назначение

Клиент отменяет свою запись со страницы записи до её начала. Время освобождается для других клиентов, мастер получает уведомление.

## 2. Доступ и условия вызова

- Знание `cancel_token`.
- Запись в статусе `confirmed`, текущий момент раньше начала (переход `confirmed → cancelled_client`, [README.md](README.md)).
- Лимитов частоты нет.

## 3. Точки входа

- API: `POST /api/public/bookings/{token}/cancel`, без тела.
- UI: кнопка «Отменить запись» на `/b/:token` ([BKG-06](client-booking-page.md)) для предстоящей записи, с `confirm()`.

## 4. Сценарий выполнения

1. `booking.Service.CancelByClient` в транзакции:
   - `LockBookingByToken` (`FOR UPDATE`); нет записи: 404 `booking_not_found`;
   - `changed` = статус ещё не `cancelled_client`;
   - `change`: тот же статус ничего не делает; иначе `CanChange` и `SetBookingStatus`, событие `status` с `actor = 'client'`.
2. Переход не разрешён (началась, отменена мастером, завершена): 409 `booking_not_cancellable`.
3. Если запись изменилась, мастеру уходит `evClientCancel` (TG-04).
4. 200 с данными страницы записи (`GetBooking`).

Фронтенд кладёт ответ в кэш `["client-booking", token]`; страница переходит в состояние «отменена».

## 5. Реализация

- Обработчик: `PublicHandler.CancelBooking` в `backend/internal/handlers/public.go:308`.
- Правила: `Service.CancelByClient` (`backend/internal/booking/service.go:182`).
- Хранилище: `LockByToken`, `SetStatus`, `AddEvent` (`store/postgres/booking.go`).
- Фронтенд: `DonePage.tsx`; `api.cancelClientBooking`.

## 6. Работа с данными

- Пишет: `bookings.status = 'cancelled_client'`, `updated_at`; `booking_events`.
- `master_message` не меняется (`SetBookingStatus` трогает его только для `cancelled_master`).
- Транзакция с блокировкой строки.

## 7. Зависимости и побочные эффекты

- Время освобождается сразу: ограничение `bookings_no_overlap` действует только на `confirmed`.
- Уведомление мастеру при привязанном Telegram ([TG-04](../telegram/event-notifications.md)).
- Причину отмены клиент указать не может.

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Неизвестный токен | 404 `booking_not_found` |
| Запись уже началась или не `confirmed` | 409 `booking_not_cancellable` |
| Повторная отмена | 200, без изменений и без второго уведомления |

- **Факт.** Минимального срока отмены нет: клиент может отменить за минуту до начала.
- **Факт.** Отмена конечна. Вернуть запись клиент не может, только записаться заново ([BKG-01](online-booking.md)).

## 9. Тестирование

- `TestBookingFlow`: отмена освобождает слот.
- `TestBookingStatus`: повторная отмена ничего не меняет; отменённую клиентом запись нельзя отметить.
- `TestMoveAndReschedule`: отменённую клиентом запись нельзя перенести.
- `TestCanChange`.
- Не найдено e2e на отмену через UI.

## 10. Расширение и безопасное изменение

- Срок отмены (например, не позже чем за N часов) добавляется в `transitions` новым условием `when` и полем настроек мастера. Интерфейс должен скрывать кнопку по тому же правилу.
- Причина отмены потребует поля в запросе и в событии `booking_events.message`, которое для клиента сейчас пустое.
