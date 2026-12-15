# PRF-01. Создание и правка профиля, адрес страницы, публикация

## 1. Назначение

Мастер создаёт свою страницу записи: имя, адрес `kaikio.com/<slug>`, телефон, Instagram, адрес салона. Потом правит эти данные, тексты о себе, основной язык страницы, шаг слотов и скрывает или публикует страницу.

## 2. Доступ и условия вызова

- JWT ([AUTH-03](../auth/session.md)).
- `GET /api/master` без профиля отвечает 404 `profile_required`. Это сигнал фронтенду показать онбординг.
- Лимитов частоты нет.

## 3. Точки входа

- API: `GET /api/master`, `PUT /api/master`.
- UI:
  - онбординг `Onboarding` в `pages/cabinet/CabinetLayout.tsx` с `ProfileForm master={null}`;
  - экран `/profile` (`pages/cabinet/ProfilePage.tsx`), блок «Данные страницы» с той же `ProfileForm`.

## 4. Сценарий выполнения

`PUT /api/master`:

1. Разбор тела. Поля: `slug`, `display_name`, `bio`, `about`, `translations`, `phone`, `address`, `instagram`, `locale`, `slot_step_min`, `is_published`.
2. `slug` приводится к нижнему регистру и обрезается. Проверки:
   - регулярное выражение `^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$` (3–40 символов): иначе 400 `slug_invalid`;
   - нет в списке `reservedSlugs` (`api`, `app`, `login`, `pro`, `my`, `b`, `staging` и ещё около 50 слов, которые совпали бы с путями сайта): иначе 400 `slug_reserved`.
3. `display_name` после обрезки не пустое: иначе 400 `name_required`.
4. `locale`: пустой заменяется языком запроса; неподдерживаемый даёт 400 `locale_invalid`.
5. `slot_step_min`: 0 заменяется на 15; не из 5, 10, 15, 20, 30, 60 даёт 400 `slot_step_invalid`.
6. `phone`, если не пустой, нормализуется (`normalizePhone`): иначе 400 `phone_invalid`. Правила ниже.
7. `instagram` принимает `@name`, `name` или ссылку на профиль и сохраняет имя пользователя (`[A-Za-z0-9._]{1,30}`): иначе 400 `instagram_invalid`.
8. `about`, если передан, проверяет `content.CleanBlocks` с ключами `experience`, `education`, `materials`: иначе 400 `details_invalid`.
9. `translations`, если переданы, проверяет `content.CleanMasterTexts`: иначе 400 `translation_invalid`.
10. `is_published`: если поле не передано, ставится `true`.
11. Транзакция:
    - `INSERT INTO masters … ON CONFLICT (user_id) DO UPDATE … RETURNING id, (xmax = 0)`. Поля `about` и `translations` при `null` в запросе не меняются (`COALESCE`).
    - Нарушение уникальности `slug`: 409 `slug_taken`.
    - Если строка вставлена: рабочие часы Пн–Сб 10:00–19:00, `business_members` с ролью `owner`, строка `staff` с именем мастера.
    - Если обновлена: `UPDATE staff SET display_name` для своей строки.
12. После коммита профиль перечитывается. Ответ 201 при создании, 200 при правке.

`GET /api/master`: `masterByUser`, ответ 200 с профилем. Поля `user_id`, `schedule_template`, `cycle_*` в JSON не попадают (`json:"-"` в `models.Master`).

Нормализация телефона (`normalizePhone`, `handlers/store.go`):

| Ввод | Результат |
|---|---|
| 9 цифр без `+`, первая не 0 | `+996` + 9 цифр |
| 10 цифр, первая 0 | `+996` + последние 9 |
| 12 цифр, начинается с `996` | `+` + цифры |
| начинается с `+996`, но длина не 13 | ошибка |
| остальное | принимается, если подходит под `^\+?[0-9]{9,15}$` |

Пробелы, дефисы и скобки удаляются до проверки.

Фронтенд (`ProfileForm`):

- `slug` подставляется из имени транслитерацией кириллицы, включая кыргызские `ң`, `ө`, `ү`, пока мастер не правил его сам.
- Телефон вводится без кода страны, `fullPhone` добавляет `+996`.
- На онбординге видны только имя, адрес страницы, телефон, Instagram и адрес. Тексты, язык, шаг и переключатель публикации появляются после создания.
- После сохранения ответ кладётся в кэш `["master"]`, кэш `["public-master"]` сбрасывается.

## 5. Реализация

- `MasterHandler.current`, `GetProfile`, `PutProfile`: `backend/internal/handlers/master.go:43`, `:56`, `:82`.
- `masterCols`, `scanMaster`, `masterByUser`, `slugRe`, `reservedSlugs`, `normalizePhone`, `normalizeInstagram`: `backend/internal/handlers/store.go`.
- `content.CleanBlocks`, `content.CleanMasterTexts`: `backend/internal/content/content.go`.
- Фронтенд: `components/ProfileForm.tsx` (`slugify`, `TRANSLIT`), `pages/cabinet/ProfilePage.tsx`, `Onboarding` в `CabinetLayout.tsx`; `api.master`, `api.saveMaster`.

## 6. Работа с данными

- Пишет: `masters` (все поля формы, `updated_at`), при создании `working_hours`, `business_members`, `staff`; при правке `staff.display_name`.
- Читает: `masters` по `user_id`.
- Транзакция: да.
- Не пишет: `timezone`, `booking_horizon_days`, `min_notice_min` остаются значениями по умолчанию (`Asia/Bishkek`, 30 дней, 60 минут).

## 7. Зависимости и побочные эффекты

- Смена `slug` меняет адрес страницы. Старый адрес перестаёт работать: перенаправлений нет. Ссылки на записи `/b/<токен>` от `slug` не зависят.
- `is_published = false` скрывает страницу и все публичные функции по `slug`: `masterBySlug` требует `is_published`. Записи по токену продолжают работать.
- Смена `locale` меняет язык страницы по умолчанию для клиентов ([PLT-01](../platform/languages.md)) и язык уведомлений мастеру в Telegram ([TG-04](../telegram/event-notifications.md)).
- `slot_step_min` влияет на сетку слотов ([SCH-03](../schedule/slots.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Профиля нет (GET) | 404 `profile_required` |
| Неверный или зарезервированный адрес | 400 `slug_invalid`, `slug_reserved` |
| Адрес занят | 409 `slug_taken` |
| Пустое имя | 400 `name_required` |
| Неверный телефон, Instagram, язык, шаг | 400 `phone_invalid`, `instagram_invalid`, `locale_invalid`, `slot_step_invalid` |
| Неверные блоки или переводы | 400 `details_invalid`, `translation_invalid` |

- **Факт.** Длина `display_name`, `bio` и `address` на сервере не ограничена, кроме общего предела тела 1 МБ. Ограничения 100, 1000 и 200 символов стоят только в полях формы. `content.MaxBioText` применяется только к переводам `bio`.
- **Факт.** Запрос без поля `is_published` публикует страницу. Фронтенд всегда передаёт поле, но другой клиент API может случайно открыть скрытую страницу.
- **Факт.** Если у мастера нет строки `staff` с его `user_id`, правка имени ничего не обновит, ошибки не будет.
- **Факт.** Телефон мастера показывается клиентам на публичной странице ([PUB-01](../public-page/master-page.md)).

## 9. Тестирование

- `TestBookingFlow` и почти все интеграционные тесты `internal/handlers` создают профиль (`PUT /api/master`, ответ 201).
- `TestDescriptionBlocks` (`blocks_test.go`): создание и правка с `about`, отказ неизвестному блоку.
- `TestTranslations` (`translations_test.go`): переводы текстов мастера.
- `TestManualBookingAndClients` (`clients_test.go`): повторный `PUT` с другим именем отвечает 200.
- `TestStaffClientsBackfill` (`internal/db/backfill_test.go`): строки `staff` и `business_members` для мастеров, созданных до 0017.
- `TestNormalizePhone`, `TestNormalizeInstagram` (`store_test.go`).
- Не найдено тестов на `slug_reserved`, `slug_taken` и на скрытие страницы `is_published = false` (поиск по `*_test.go`).

## 10. Расширение и безопасное изменение

- Добавить в API `timezone`, `booking_horizon_days`, `min_notice_min`: колонки и проверки в базе уже есть, нужны поля в `profileRequest`, запросе и форме ([GAP-02](../../07-gaps.md)).
- Новый путь сайта на kaikio.com нужно добавить в `reservedSlugs`, иначе он может совпасть с адресом мастера. Уже занятые адреса это не освободит.
- При переходе на `businesses` ([ADR 0013](../../../adr/0013-data-model-business.md)) `slug`, пояс и настройки записи уходят в бизнес, а имя и фото в `staff`. Этот обработчик придётся разделить.
- Ограничить длину текстов на сервере можно без миграции, в обработчике или в `content`.
