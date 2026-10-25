# Записи

## Назначение и границы

Раздел описывает жизнь записи клиента к мастеру: создание (клиентом онлайн или мастером вручную), смену статуса, перенос мастером и клиентом, страницу записи у клиента и журнал изменений.

Свободное время и проверка слота описаны в [schedule/slots.md](../schedule/slots.md). Уведомления о событиях записи описаны в [telegram/event-notifications.md](../telegram/event-notifications.md), напоминания в [telegram/reminders.md](../telegram/reminders.md). Чат по записи описан в [chat](../chat/README.md), отзыв в [reviews/leave-review.md](../reviews/leave-review.md). Экраны кабинета, где мастер видит записи, описаны в [cabinet](../cabinet/README.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| BKG-01 | Онлайн-запись клиентом | [online-booking.md](online-booking.md) |
| BKG-02 | Ручная запись мастером | [manual-booking.md](manual-booking.md) |
| BKG-03 | Список записей мастера | [master-bookings-list.md](master-bookings-list.md) |
| BKG-04 | Смена статуса мастером | [status-by-master.md](status-by-master.md) |
| BKG-05 | Перенос записи мастером | [move-by-master.md](move-by-master.md) |
| BKG-06 | Страница записи у клиента | [client-booking-page.md](client-booking-page.md) |
| BKG-07 | Отмена записи клиентом | [cancel-by-client.md](cancel-by-client.md) |
| BKG-08 | Согласие клиента с переносом | [accept-move.md](accept-move.md) |
| BKG-09 | Перенос записи клиентом | [reschedule-by-client.md](reschedule-by-client.md) |
| BKG-10 | Журнал событий записи | [booking-history.md](booking-history.md) |

## Статусы и переходы

Это единственное место в документации, где перечислены переходы. Источник: таблица `transitions`, функции `CanChange` и `CanMove` в `backend/internal/booking/booking.go`.

| Из | В | Кто | Когда | Через |
|---|---|---|---|---|
| `confirmed` | `cancelled_master` | мастер | в любое время, до и после начала | BKG-04 |
| `confirmed` | `completed` | мастер | после начала | BKG-04 |
| `confirmed` | `no_show` | мастер | после начала | BKG-04 |
| `completed` | `confirmed` | мастер | после начала (отмена отметки) | BKG-04 |
| `no_show` | `confirmed` | мастер | после начала (отмена отметки) | BKG-04 |
| `confirmed` | `cancelled_client` | клиент | до начала | BKG-07 |
| `cancelled_master` | `confirmed` | клиент | в любое время, только выбором нового времени | BKG-09 |

Перенос без смены статуса (`CanMove`):

- мастер переносит любую запись в статусе `confirmed`, время не проверяется ни до, ни после начала (BKG-05);
- клиент переносит запись `confirmed` до её начала, а запись `cancelled_master` в любое время (BKG-09).

Прочие правила:

- **Факт.** Запрос на тот же статус, что уже стоит, ничего не меняет и не считается ошибкой (`Service.change`). Повторное нажатие не даёт ошибки.
- **Факт.** `cancelled_client` — конечный статус. `cancelled_master` мастер вернуть не может, вернуть его может только клиент новым временем.
- **Факт.** Переход в `confirmed` из `completed` или `no_show` может упасть на `bookings_no_overlap`, если время уже занято другой подтверждённой записью. Ответ 409 `slot_unavailable` (BKG-04).

## Общий поток

```mermaid
flowchart LR
  New([BKG-01 онлайн<br/>BKG-02 вручную]) --> C[confirmed]
  C -- "мастер, после начала" --> Done[completed]
  C -- "мастер, после начала" --> NS[no_show]
  Done -- "мастер: отменить отметку" --> C
  NS -- "мастер: отменить отметку" --> C
  C -- "клиент, до начала" --> CC[cancelled_client]
  C -- "мастер, в любое время" --> CM[cancelled_master]
  CM -- "клиент выбирает новое время" --> C
  C -- "мастер переносит:<br/>moved_from = старое время" --> C
  C -- "клиент соглашается:<br/>moved_from = NULL" --> C
  C -- "клиент переносит до начала" --> C
```

Каждый переход и перенос идёт в одной транзакции: блокировка строки `FOR UPDATE`, проверка правила, изменение `bookings`, строка в `booking_events`. После успешной транзакции обработчик ставит в очередь уведомление в Telegram (TG-04). Ручная запись уведомления не создаёт.

## Зависимости

- `internal/booking`: правила (`booking.go`) и `Service` (`service.go`), интерфейсы `Repo` и `Slots`.
- `internal/store/postgres/booking.go` и `queries/booking.sql`: реализация `Repo`.
- `schedule.Service` как `booking.Slots` (только для клиентских действий).
- Обработчики `handlers/public.go`, `handlers/master.go`, `handlers/clients.go`; уведомления `handlers/notify.go`.
- Таблицы `bookings`, `booking_events`, `clients`, `staff`: [03-data/schema.md](../../03-data/schema.md).
- Слои и пакеты: [02-architecture.md](../../02-architecture.md).

## Вне раздела

- Предоплата, оплата, депозиты: в коде нет.
- Запись на несколько услуг сразу, групповые записи, лист ожидания: в коде нет.
- Выбор сотрудника при записи: в коде нет, запись идёт на первую строку `staff` мастера (ADR 0013).
- Удаление записи: API нет. Записи удаляются только каскадом вместе с мастером.
- Просмотр журнала событий: API и экрана нет ([GAP-03](../../07-gaps.md)).

## Технические ограничения

- **Факт.** Защиту от двойной записи держит ограничение базы, а не код ([03-data/schema.md](../../03-data/schema.md), «Защита от двойной записи»).
- **Факт.** Выходные (`time_off`) проверяются только для клиентских действий через слоты. Ручная запись и перенос мастером их не проверяют.
- **Факт.** Ссылка клиента — это `cancel_token` (24 случайных байта, 48 hex-символов). Кто знает ссылку, тот видит запись с телефоном и комментарием клиента, может её отменить, перенести, писать в чат и оставить отзыв. Срока действия у ссылки нет.
- **Факт.** Публичные методы записи не ограничены по частоте (в `handlers/public.go` лимитеры не вызываются; общая картина в [09-security-reliability.md](../../09-security-reliability.md)).
- **Факт.** В записи хранится снимок услуги: название, цена и длительность. Правка услуги не меняет старые записи.
