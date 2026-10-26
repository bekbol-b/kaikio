# BKG-04. Смена статуса мастером

## 1. Назначение

Мастер отмечает, как прошёл визит (пришёл, не пришёл), отменяет запись с сообщением клиенту или снимает ошибочную отметку. Правила переходов: [README.md](README.md), «Статусы и переходы».

## 2. Доступ и условия вызова

- JWT мастера и профиль.
- Только своя запись: блокировка `LockBookingForMaster` по `id` и `master_id`.
- Разрешённые целевые статусы в запросе: `confirmed`, `cancelled_master`, `completed`, `no_show`.

## 3. Точки входа

- API: `PATCH /api/master/bookings/{id}`, тело `{"status", "message"}`. `message` — текст клиенту, сохраняется только при отмене.
- UI: лист записи `BookingSheet` (`pages/cabinet/BookingSheet.tsx`), открывается из «Сегодня», календаря дня и недели и карточки клиента.

## 4. Сценарий выполнения

Сервер (`MasterHandler.UpdateBooking`):

1. Разбор тела, иначе 400 `invalid_body`. Сообщение обрезается по краям.
2. Статус не из списка: 400 `status_invalid`. Сообщение длиннее 500 символов (`maxMasterMessage`): 400 `invalid_body`.
3. `booking.Service.SetStatusByMaster` в транзакции:
   - блокировка строки; нет записи: `ErrNotFound`;
   - `change`: тот же статус ничего не делает; иначе `CanChange`, затем `SetBookingStatus` и событие `status` в `booking_events`;
   - чтение записи.
4. Ответы: 404 `booking_not_found`, 409 `status_change_invalid`, 409 `slot_unavailable` (снятие отметки упёрлось в `bookings_no_overlap`).
5. Если статус стал `cancelled_master`, а раньше им не был, клиенту уходит уведомление `evMasterCancel` (TG-04, только при привязанном Telegram).
6. 200 с записью.

`SetBookingStatus` меняет `master_message` только при переходе в `cancelled_master` и ставит `updated_at = now()`.

Фронтенд (`BookingSheet`), только для записи в статусе `confirmed`:

- до начала: кнопки «Перенести» ([BKG-05](move-by-master.md)) и «Отменить». Отмена открывает `ChangeForm` с полем сообщения до 500 символов;
- после начала: «Пришёл» (`completed`), «Не пришёл» (`no_show`) и «Отменить» с `confirm()` без сообщения.

Для `completed` и `no_show` есть кнопка «Отменить отметку» (`confirmed`). После отмены с сообщением экран `TellClient` готовит текст для WhatsApp на языке клиента со ссылкой `/b/<client_token>` и кнопку копирования ссылки.

Также в листе: звонок, WhatsApp, переход в чат по записи ([CHT-02](../chat/master-chat.md)), переход в карточку клиента, строка отзыва `ReviewRow` ([REV-03](../reviews/moderate-reviews.md)).

## 5. Реализация

- Обработчик: `MasterHandler.UpdateBooking`, `masterStatuses`, `maxMasterMessage` в `backend/internal/handlers/master.go:538`.
- Правила: `SetStatusByMaster`, `change` (`backend/internal/booking/service.go:146`, `:162`); `CanChange`, `transitions` (`booking.go`).
- Хранилище: `LockForMaster`, `SetStatus`, `AddEvent`, `Get` (`store/postgres/booking.go`); `LockBookingForMaster`, `SetBookingStatus`, `AddBookingEvent`, `GetBooking` (`queries/booking.sql`).
- Фронтенд: `BookingSheet.tsx` (`BookingSheet`, `ChangeForm`, `TellClient`, `ReviewRow`, `statusTone`); `api.setBookingStatus`.

## 6. Работа с данными

- Пишет: `bookings.status`, `master_message` (при отмене), `updated_at`; `booking_events` (`status`, `actor = 'master'`, `from_status`, `to_status`, `message`).
- Транзакция с блокировкой строки `FOR UPDATE`.

## 7. Зависимости и побочные эффекты

- Отмена освобождает время: `bookings_no_overlap` действует только для `confirmed`, слот снова доступен клиентам ([SCH-03](../schedule/slots.md)).
- Отзыв клиент может оставить по записи `completed` или прошедшей `confirmed` в течение 30 дней от начала (`canReview`). Отметка `no_show` или отмена закрывает эту возможность ([REV-02](../reviews/leave-review.md)).
- Статус влияет на счётчики в базе клиентов: визиты и сумма считаются по `completed` и прошедшим `confirmed`, неявки по `no_show` ([CLI-01](../clients/clients-list.md)).
- Уведомление клиенту только при отмене. Отметки «пришёл» и «не пришёл» клиенту не отправляются.

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Статус не из списка мастера | 400 `status_invalid` |
| Сообщение длиннее 500 | 400 `invalid_body` |
| Чужая или несуществующая запись | 404 `booking_not_found` |
| `id` не число | разбор ошибки игнорируется, `id = 0`, 404 |
| Переход не разрешён (например, отметка до начала) | 409 `status_change_invalid` |
| Снятие отметки на занятое время | 409 `slot_unavailable` |

- **Факт.** Отмена мастером конечна для мастера: вернуть `cancelled_master` в `confirmed` он не может, только клиент через перенос.
- **Факт.** После начала визита UI отменяет запись без сообщения клиенту, хотя API принимает сообщение и в этом случае.
- **Факт.** Комментарий к `TellClient` в коде говорит, что Kaikio пока не пишет клиентам. При этом клиент с привязанным Telegram получает уведомление об отмене (TG-04). Комментарий отстаёт от кода.

## 9. Тестирование

- `TestBookingStatus` (`internal/handlers/status_test.go`): отметка до визита запрещена; после визита «пришёл», снятие отметки, «не пришёл»; тот же статус — без изменений; отмена конечна; запись, отменённую клиентом, нельзя отметить; каждое изменение в журнале один раз.
- `TestCanChange` (`internal/booking/booking_test.go`).
- `TestMoveAndReschedule`: отмена мастером с сообщением.
- Не найдено e2e на отметки и отмену из `BookingSheet`.

## 10. Расширение и безопасное изменение

- Новый статус: `CHECK` в `bookings` (миграция), константы в `booking.go` и `models`, `transitions`, `masterStatuses`, `statusTone` и тексты `status.*` в трёх языках, условие `bookings_no_overlap`, если статус должен занимать время.
- Причина неявки или отмены сейчас хранится только как текст `master_message` при отмене. Структурированная причина потребует отдельного поля.
- Правила переходов меняются только в `transitions`. Обработчики их не дублируют, но фронтенд скрывает кнопки по своей логике (`started` в `BookingSheet`).
