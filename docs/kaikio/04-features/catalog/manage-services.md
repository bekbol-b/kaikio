# CAT-01. Управление услугами

## 1. Назначение

Мастер ведёт список услуг: название, цена в сомах, длительность, описание, видимость для клиентов. Клиенты записываются только на активные услуги, мастер вручную может записать на любую.

## 2. Доступ и условия вызова

- JWT и существующий профиль: без профиля 404 `profile_required` (`MasterHandler.current`).
- Услуга всегда ищется в паре с `master_id` текущего мастера. Чужая услуга неотличима от несуществующей: 404 `service_not_found`.

## 3. Точки входа

- API: `GET /api/master/services`, `POST /api/master/services`, `PUT /api/master/services/{id}`, `DELETE /api/master/services/{id}`.
- UI: `/services` (`pages/cabinet/ServicesPage.tsx`). На телефоне редактор открывается листом (`Sheet`), на компьютере стоит справа от списка.

## 4. Сценарий выполнения

Создание и правка:

1. Разбор тела: `name`, `description`, `details`, `translations`, `price`, `duration_min`, `is_active` (по умолчанию `true`), `sort_order`.
2. `catalog.Input.Clean`:
   - обрезка `name` и `description`;
   - `details`, если переданы, проверяет `content.CleanBlocks` ([CAT-02](description-blocks.md));
   - `translations`, если переданы, проверяет `content.CleanServiceTexts` ([CAT-04](translations.md));
   - пустое название: `name_required`;
   - цена вне 0–10 000 000: `price_invalid`;
   - длительность вне 5–720 минут: `duration_invalid`.
3. Создание: пустые `details` и `translations` заменяются на `{}`, `INSERT … RETURNING`, ответ 201.
4. Правка: `UPDATE … WHERE id AND master_id`; `details` и `translations`, равные `null`, не меняются (`COALESCE(sqlc.narg(…))`). Нет строки: 404 `service_not_found`. Ответ 200.

Удаление: `DELETE … WHERE id AND master_id`, 0 строк даёт 404 `service_not_found`, иначе 204. У записей с этой услугой `service_id` становится `NULL`, снимок названия, цены и длительности остаётся.

Список: все услуги мастера, включая скрытые, по `sort_order, id`.

Фронтенд после сохранения или удаления сбрасывает кэш `["services"]` и `["public-master"]`. Удаление спрашивает подтверждение (`confirm`).

## 5. Реализация

- Обработчики: `ListServices`, `CreateService`, `UpdateService`, `DeleteService`, `catalogError` в `backend/internal/handlers/master.go:262`–`:345`.
- Правила: `backend/internal/catalog/catalog.go` (`Input.Clean`, `Service`, `Repo`, `MaxPrice`, `MinDurationMin`, `MaxDurationMin`).
- Хранилище: `backend/internal/store/postgres/catalog.go`, `queries/catalog.sql`.
- Фронтенд: `ServicesPage`, `ServiceEditor`, `DetailsEditor` в `pages/cabinet/ServicesPage.tsx`; `api.services`, `api.createService`, `api.updateService`, `api.deleteService`.

## 6. Работа с данными

- Пишет и читает `services`. Индекс `services_master_idx (master_id, sort_order, id)` обслуживает список.
- Удаление косвенно меняет `bookings.service_id` (`ON DELETE SET NULL`, индекс `bookings_service_idx`).
- Транзакций нет: каждая операция — один запрос.

## 7. Зависимости и побочные эффекты

- Скрытая услуга (`is_active = false`) пропадает с публичной страницы и из онлайн-записи ([PUB-01](../public-page/master-page.md), [BKG-01](../booking/online-booking.md)), но остаётся в ручной записи ([BKG-02](../booking/manual-booking.md)).
- Первые три услуги попадают в описание превью ссылки, если у мастера нет текста о себе ([PUB-02](../public-page/link-preview.md)).
- Длительность услуги задаёт длину слота при записи ([SCH-03](../schedule/slots.md)). Изменение длительности не меняет уже созданные записи.

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Пустое название | 400 `name_required` |
| Цена или длительность вне пределов | 400 `price_invalid`, `duration_invalid` |
| Неверные блоки или переводы | 400 `details_invalid`, `translation_invalid` |
| Чужая или удалённая услуга | 404 `service_not_found` |
| `id` в пути не число при правке | 404 `service_not_found` |
| `id` в пути не число при удалении | разбор ошибки игнорируется, `id = 0`, ответ 404 `service_not_found` |

- **Факт.** Длина `name` и `description` на сервере не ограничена. Форма ограничивает 100 и 500 символов.
- **Факт.** Удаление физическое. После удаления «записаться снова» для старых записей этой услуги не сработает: у записи нет `service_id` (**вывод** из `ClientPage` и `MyPage`, которые передают `service_id` в ссылку на запись).
- **Факт.** Длительность в форме меняется шагом 5 минут (`step={5}`), сервер принимает любое целое в пределах.

## 9. Тестирование

- `TestClean` (`internal/catalog/catalog_test.go`): правила `Input.Clean`.
- `TestBookingFlow` (`internal/handlers/booking_flow_test.go`): создание услуги и запись на неё.
- `TestDescriptionBlocks`, `TestTranslations`: создание и правка с блоками и переводами.
- e2e: `details.spec.ts` и `translations.spec.ts` создают услугу через форму.
- Не найдено тестов на удаление услуги, на которую есть записи (поиск `DELETE` по `/api/master/services` в тестах).

## 10. Расширение и безопасное изменение

- Перестановку услуг можно сделать без миграции: `sort_order` уже есть и учитывается в списке.
- Мягкое удаление (флаг или `deleted_at`) сохранит связь записей с услугой. Сейчас эту роль частично выполняет `is_active`.
- Услуги сотрудников по [ADR 0013](../../../adr/0013-data-model-business.md) требуют таблицы `staff_services` и изменят расчёт длительности и цены в записи.
- Серверный предел длины названия стоит добавить в `catalog.Clean`, рядом с пределом для переводов.
