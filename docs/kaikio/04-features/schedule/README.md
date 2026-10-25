# График и слоты

## Назначение и границы

Раздел описывает, когда мастер работает и когда к нему можно записаться: недельные рабочие часы с шаблоном и сменным циклом, выходные и перерывы, расчёт свободных времён для клиента.

Сами записи, которые занимают время, описаны в [booking](../booking/README.md). Экраны календаря, где мастер видит дни и закрывает их, описаны в [cabinet/calendar.md](../cabinet/calendar.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| SCH-01 | Рабочие часы и шаблоны графика | [working-hours.md](working-hours.md) |
| SCH-02 | Выходные и перерывы | [time-off.md](time-off.md) |
| SCH-03 | Расчёт свободных слотов | [slots.md](slots.md) |

## Общий поток

```mermaid
flowchart TD
  S[(masters: timezone, slot_step_min,<br/>min_notice_min, booking_horizon_days,<br/>schedule_template, cycle_*)] --> Svc[schedule.Service]
  H[(working_hours)] --> Svc
  B[(bookings: confirmed)] --> Busy[BusyPeriods]
  T[(time_off)] --> Busy
  Busy --> Svc
  Svc -- "Days: слоты и загрузка по дням" --> API[GET /api/public/masters/slug/slots]
  Svc -- "Fits: время свободно?" --> BK[booking.Service:<br/>онлайн-запись, перенос клиентом]
  API --> UI1[TimeStep: 14 дней]
  API --> UI2[NewBookingSheet: подсказки мастеру]
```

## Зависимости

- `internal/schedule`: чистые функции расчёта (`slots.go`) и `Service` поверх `Repo` (`service.go`).
- `internal/store/postgres/schedule.go`, `queries/schedule.sql`.
- Таблицы `masters`, `working_hours`, `time_off`, `bookings`: [03-data/schema.md](../../03-data/schema.md).
- `schedule.Service` реализует интерфейс `booking.Slots` ([02-architecture.md](../../02-architecture.md), раздел 3.3).

## Вне раздела

- Изменение горизонта записи, минимального времени до записи и часового пояса: API нет ([GAP-02](../../07-gaps.md)).
- Перерыв между записями (буфер), разные часы для разных услуг, график сотрудников: в коде нет.
- Праздничные дни: отдельной сущности нет, мастер закрывает их выходными.

## Технические ограничения

- **Факт.** Время рабочих часов хранится без пояса, слоты считаются в поясе мастера. Пояс берётся из `masters.timezone`, при ошибке загрузки `Asia/Bishkek` (`schedule.Location`).
- **Факт.** Шаблоны «5/2», «6/1», «вечер» — только пресеты во фронтенде. Сервер хранит название шаблона, но по нему ничего не считает. Считает только сменный цикл.
- **Факт.** Логика «работает ли день по циклу» написана дважды: `Cycle.Works` в Go и `cycleWorks` в `frontend/web/src/time.ts`.
- **Факт.** Выходные не участвуют в ограничении базы против пересечений. Ручная запись и перенос мастером могут попасть на выходной ([03-data/schema.md](../../03-data/schema.md), «Защита от двойной записи»).
