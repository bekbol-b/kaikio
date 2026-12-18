# BKG-03. Список записей мастера

## 1. Назначение

Отдаёт кабинету записи мастера за диапазон дат. На нём построены экран «Сегодня», календарь дня и недели.

## 2. Доступ и условия вызова

- JWT мастера и профиль.
- Только свои записи (`WHERE master_id = $1`).

## 3. Точки входа

- API: `GET /api/master/bookings?from=YYYY-MM-DD&to=YYYY-MM-DD`.
- UI: `TodayPage.tsx` (ключ кэша `["bookings", today, today]`), `CalendarPage.tsx` (`["bookings", from, to]`), `WeekView.tsx` (`["bookings", start, end]`). Описание экранов: [CAB-02](../cabinet/today.md), [CAB-03](../cabinet/calendar.md).

## 4. Сценарий выполнения

1. Пояс мастера (`masterLoc`).
2. По умолчанию `from` — начало сегодняшнего дня, `to` — `from` плюс 31 день (не включая). Комментарий в коде говорит «сегодня и следующие 30 дней», что совпадает.
3. `from` и `to` — даты в поясе мастера. `to` включительно: к нему прибавляется день. Неверная дата: 400 `date_invalid`.
4. `from` не раньше `to` или диапазон больше 370 дней: 400 `date_invalid`.
5. Запрос `SELECT bookingCols FROM bookings WHERE master_id AND starts_at >= from AND starts_at < to ORDER BY starts_at`.
6. Ответ: массив записей во всех статусах.

Поля записи (`bookingCols`, `handlers/store.go:50`): `id`, `service_id`, `service_name`, `price`, `duration_min`, `client_name`, `client_phone`, `client_note`, `client_locale`, `starts_at`, `ends_at`, `status`, `source`, `created_at`, `master_message`, `moved_from`, `cancel_token` (в JSON `client_token`) и оценка отзыва подзапросом (`review_rating`).

## 5. Реализация

- Обработчик: `MasterHandler.ListBookings` в `backend/internal/handlers/master.go:480`; `bookingCols`, `scanBooking` в `handlers/store.go`.
- Запрос написан в обработчике строкой SQL, не через `store/postgres`.
- Фронтенд: `api.bookings(from, to)`.

## 6. Работа с данными

- Читает `bookings` по индексу `bookings_master_time_idx (master_id, starts_at)`, `reviews` подзапросом на каждую строку.
- Ничего не пишет.

## 7. Зависимости и побочные эффекты

- Изменения записей ([BKG-02](manual-booking.md), [BKG-04](status-by-master.md), [BKG-05](move-by-master.md)) сбрасывают кэш `["bookings"]` во фронтенде.
- `client_token` нужен кабинету для ссылки клиенту `/b/<token>` в сообщениях WhatsApp (`BookingSheet`, [BKG-04](status-by-master.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Неверный формат даты | 400 `date_invalid` |
| `from` позже `to` или диапазон больше 370 дней | 400 `date_invalid` |

- **Факт.** Пагинации нет. Ответ за 370 дней содержит все записи периода.
- **Факт.** Фильтра по статусу нет: отменённые записи приходят вместе с остальными, фильтрует фронтенд.
- **Факт.** Запись, которая началась до `from` и закончилась после, в ответ не попадает: отбор идёт по `starts_at`.
- **Факт.** Ответ содержит `cancel_token` каждой записи. Кто получил доступ к сессии мастера, получает и ссылки, которые управляют записями от имени клиентов.
- **Факт.** Кэш на сервере не используется. Каждое открытие экрана — запрос к базе.

## 9. Тестирование

- `TestManualBookingAndClients`, `TestBookingStatus`, `TestMoveAndReschedule` читают записи через этот маршрут косвенно.
- e2e `desktop.spec.ts`: запись видна в календаре недели.
- Не найдено тестов на границы диапазона и `date_invalid`.

## 10. Расширение и безопасное изменение

- При переносе запроса в `store/postgres` (ADR 0011) поля должны совпасть с `bookingCols`, иначе сломается `scanBooking` и типы `Booking` во фронтенде (`frontend/web/src/api.ts`).
- Если записей станет много, пагинацию или фильтр по статусу нужно добавить и в API, и в три экрана, которые используют маршрут.
- Подзапрос оценки отзыва на каждую строку можно заменить `LEFT JOIN`, как в `GetBooking` (`queries/booking.sql`).
