# SCH-01. Рабочие часы и шаблоны графика

## 1. Назначение

Мастер задаёт, в какие дни недели и часы он принимает. Можно выбрать готовый шаблон (5/2, 6/1, 2/2, вечерний) или настроить дни вручную, добавить перерыв, а для сменного графика 2/2 указать первый рабочий день.

## 2. Доступ и условия вызова

- JWT и профиль ([PRF-01](../profile/master-profile.md)).
- Изменение заменяет всю неделю целиком.

## 3. Точки входа

- API: `GET /api/master/schedule`, `PUT /api/master/schedule/hours`.
- UI: `/schedule` (`pages/cabinet/SchedulePage.tsx`), форма `HoursForm`. Ссылка «Рабочее время» в профиле показывает краткую сводку (`hoursSummary` в `ProfilePage.tsx`).

## 4. Сценарий выполнения

`PUT /api/master/schedule/hours`, тело `{"template", "cycle": {"on", "off", "start"} | null, "working_hours": [{"weekday", "start", "end"}]}`:

1. Разбор тела.
2. `cycle.start` разбирается как `YYYY-MM-DD`: иначе 400 `cycle_invalid`.
3. Каждое время разбирает `schedule.ParseHHMM`: ровно 5 символов `ЧЧ:ММ`, часы 0–24, минуты 0–59, `24:00` допустимо. Иначе 400 `hours_invalid`.
4. `schedule.Service.SetWeek`:
   - пустой шаблон становится `custom`; неизвестный: `ErrTemplateInvalid`, ответ 400 `invalid_body`;
   - шаблон `2/2` без цикла: 400 `cycle_invalid`;
   - цикл с `on` или `off` вне 1–14 или без даты: 400 `cycle_invalid`;
   - `ValidateWeek`: день недели 1–7, начало раньше конца, конец не позже 24:00, интервалы одного дня не пересекаются. Иначе 400 `hours_invalid`.
5. `ScheduleRepo.SaveWeek` в одной транзакции: обновляет `schedule_template` и `cycle_*` в `masters`, удаляет все `working_hours` мастера и вставляет новые.
6. Ответ: тот же JSON, что у `GET /api/master/schedule`.

`GET /api/master/schedule` отдаёт `timezone`, `template`, `cycle` (или `null`), `working_hours` и будущие выходные `time_off` (`ends_at > now()`).

Фронтенд (`HoursForm`):

| Шаблон | Что ставит форма |
|---|---|
| `5/2` | Пн–Пт 10:00–19:00 |
| `6/1` | Пн–Сб 10:00–19:00 |
| `2/2` | все 7 дней 10:00–20:00 и цикл `{on: 2, off: 2, start}`; часы понедельника копируются на все дни |
| `evening` | Пн–Сб 18:00–21:00 |
| `custom` | оставляет текущую неделю |

- Включение или выключение дня переводит шаблон в `custom`.
- «Добавить перерыв» (`withBreak`) делит последний интервал часом обеда (13:00, если помещается) или добавляет интервал после него.
- Конец дня `24:00` показывается как `23:59` и отправляется обратно как `24:00` ([03-data/schema.md](../../03-data/schema.md), `working_hours`).
- После сохранения кэш `["schedule"]` обновляется, кэш `["slots"]` сбрасывается.

Как цикл работает при расчёте: день рабочий, если `(дни от cycle_start) mod (on + off) < on`. Часы такого дня берутся из недели по дню недели (`Cycle.Works`, `Slots` в `schedule/slots.go`).

## 5. Реализация

- Обработчики: `GetSchedule`, `PutWorkingHours`, `scheduleResponse`, `cycleJSON` в `backend/internal/handlers/master.go:332`–`:423`.
- Правила: `SetWeek`, `Week`, `Templates`, `MaxCycleDays` (`backend/internal/schedule/service.go`); `ValidateWeek`, `ParseHHMM`, `FormatHHMM`, `Cycle.Works` (`slots.go`).
- Хранилище: `Settings`, `Hours`, `SaveWeek` (`backend/internal/store/postgres/schedule.go`); запросы `ScheduleSettings`, `WorkingHours`, `SetScheduleTemplate`, `DeleteWorkingHours`, `AddWorkingHours` (`queries/schedule.sql`).
- Фронтенд: `SchedulePage.tsx` (`PRESETS`, `toWeek`, `withBreak`, `HoursForm`); `cycleWorks` в `time.ts`; `api.schedule`, `api.saveHours`.

## 6. Работа с данными

- Пишет: `masters.schedule_template`, `cycle_on`, `cycle_off`, `cycle_start`; `working_hours` (удаление и вставка).
- Читает: `masters`, `working_hours`, `time_off`.
- Транзакция: `pgx.BeginFunc` в `SaveWeek`.

## 7. Зависимости и побочные эффекты

- Новые часы сразу меняют слоты для клиентов ([SCH-03](slots.md)).
- Существующие записи не проверяются и не переносятся. Запись вне новых часов остаётся в силе.
- Экраны «Сегодня» и календарь используют часы и цикл для подписей дней ([CAB-02](../cabinet/today.md), [CAB-03](../cabinet/calendar.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Время не в формате `ЧЧ:ММ` | 400 `hours_invalid` |
| Пересечение интервалов одного дня | 400 `hours_invalid` |
| Неизвестный шаблон | 400 `invalid_body` |
| Неверный цикл | 400 `cycle_invalid` |
| Пустая неделя | принимается: мастер не принимает ни в один день |

- **Факт.** Ошибка неизвестного шаблона отдаётся общим кодом `invalid_body`, а не отдельным.
- **Факт.** Цикл можно сохранить с любым шаблоном, не только `2/2`. Форма шлёт цикл только для `2/2`.
- **Факт.** Форма поддерживает только цикл 2/2, хотя сервер принимает любой от 1/1 до 14/14.

## 9. Тестирование

- `TestValidateWeek`, `TestParseHHMM`, `TestCycleWorks`, `TestSlotsFollowCycle`, `TestSlotsRespectBreaks`, `TestSlotsDayOff` (`internal/schedule/slots_test.go`).
- `TestSetWeek` (`internal/schedule/service_test.go`).
- `TestScheduleTemplates` (`internal/handlers/schedule_test.go`): шаблоны и цикл через API.
- e2e: прямого сценария правки графика нет; `days-off.spec.ts` касается выходных.

## 10. Расширение и безопасное изменение

- Другие сменные циклы (1/1, 3/3) можно добавить только во фронтенде: сервер и база их уже поддерживают.
- Предупреждение о записях вне новых часов потребует запроса будущих записей при сохранении. Сейчас этого нет.
- Если цикл станет зависеть от шаблона, проверку нужно делать в `SetWeek`, а не в обработчике.
- `Cycle.Works` и `cycleWorks` должны давать один результат. При изменении правила менять оба места и тесты.
