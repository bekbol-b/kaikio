# BKG-10. Журнал событий записи

## 1. Назначение

Каждое изменение записи через `booking.Service` оставляет строку в `booking_events`: кто сделал (мастер или клиент), что именно (создание, смена статуса, перенос, согласие), старое и новое значение, сообщение. Миграция 0015 называет цель: история записи по ADR 0013, строки только добавляются.

## 2. Доступ и условия вызова

- Внутренний механизм, API нет. Пишется в той же транзакции, что и изменение записи.
- Чтение в приложении отсутствует ([GAP-03](../../07-gaps.md)).

## 3. Точки входа

- Код: `booking.Repo.AddEvent`, вызовы из `Service.Create`, `change`, `MoveByMaster`, `RescheduleByClient`, `AcceptByClient`.
- UI: нет.

## 4. Сценарий выполнения

| Действие | `kind` | `actor` | `from_status` → `to_status` | Время | `message` |
|---|---|---|---|---|---|
| Онлайн-запись ([BKG-01](online-booking.md)) | `created` | `client` | `confirmed` → `confirmed` | `to_starts_at` | пусто |
| Ручная запись ([BKG-02](manual-booking.md)) | `created` | `master` | `confirmed` → `confirmed` | `to_starts_at` | пусто |
| Статус мастером ([BKG-04](status-by-master.md)) | `status` | `master` | старый → новый | нет | сообщение мастера |
| Отмена клиентом ([BKG-07](cancel-by-client.md)) | `status` | `client` | `confirmed` → `cancelled_client` | нет | пусто |
| Перенос мастером ([BKG-05](move-by-master.md)) | `moved` | `master` | статус не меняется | старое и новое | сообщение мастера |
| Перенос клиентом ([BKG-09](reschedule-by-client.md)) | `moved` | `client` | старый → `confirmed` | старое и новое | пусто |
| Согласие ([BKG-08](accept-move.md)) | `accepted` | `client` | статус не меняется | нет | пусто |

Запрос на тот же статус и согласие без переноса событий не создают.

## 5. Реализация

- Типы: `Kind`, `Event` (`backend/internal/booking/service.go:22`–`:41`).
- Хранилище: `BookingRepo.AddEvent`, `nullTime` (`backend/internal/store/postgres/booking.go:91`, `:100`); `AddBookingEvent` (`queries/booking.sql`).
- Миграции: `0015_booking_events.sql`, `0016_booking_events_kind.sql`.

## 6. Работа с данными

- Пишет `booking_events`. Описание таблицы: [03-data/schema.md](../../03-data/schema.md), `booking_events`.
- Нулевое время сохраняется как `NULL` (`nullTime`).
- Строки, созданные до 0016, получили `kind = 'status'` по умолчанию миграции.

## 7. Зависимости и побочные эффекты

- Изменения мимо `booking.Service` в журнал не попадают: привязка Telegram к записи (TG-03), `/stop` (TG-01), отметки напоминаний (TG-05), каскадное удаление вместе с мастером.
- Журнал удаляется вместе с записью (`ON DELETE CASCADE`). Комментарий в миграции 0015 планирует `RESTRICT` после мягкого удаления аккаунтов (ADR 0012).

## 8. Граничные случаи и ошибки

- **Факт.** Ошибка записи события откатывает всю транзакцию: изменение записи без события невозможно.
- **Факт.** `from_status` и `to_status` не ограничены `CHECK`, в отличие от `bookings.status`.
- **Факт.** Записи, созданные до 0015, событий `created` не имеют. Миграции их не дописывают (поиск `INSERT INTO booking_events` в `backend/migrations/`).

## 9. Тестирование

- `TestBookingStatus` (`internal/handlers/status_test.go`): каждое изменение статуса в журнале ровно один раз.
- `TestMoveAndReschedule` (`internal/handlers/reschedule_test.go`): журнал первой записи с действующими лицами и временами переносов.
- `TestStaffClientsBackfill` в `internal/db/backfill_test.go` применяет миграции до 0016 (проверяет перенос данных ADR 0013, не сам журнал).

## 10. Расширение и безопасное изменение

- Экран истории: нужен маршрут чтения по `booking_id` с проверкой `master_id` и индекс уже есть (`booking_events_booking_id_idx`).
- Новое действие с записью нужно провести через `booking.Service`, иначе оно не попадёт в журнал.
- Новый `kind` требует изменения `CHECK` в миграции и константы в `service.go`.
