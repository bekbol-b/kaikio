# Схема данных

Схема собрана из миграций `backend/migrations/0001_init.sql` … `0018_customers.sql`. Для проверки миграции применены по порядку к пустой базе PostgreSQL 16, и описания ниже сверены с выводом `\d <таблица>`. Почему данные устроены именно так, разобрано в [decisions.md](decisions.md).

Идентификаторы функций (`BKG-01` и другие) ведут в инвентарь [00-index.md](../00-index.md).

## Состав

| Таблица | Назначение | Миграция | Пишут | Читают |
|---|---|---|---|---|
| `users` | аккаунты людей (пока только мастеров) | 0001, 0002, 0004 | AUTH-01, AUTH-04, AUTH-05, AUTH-06 | AUTH-02, AUTH-03 и все функции AUTH |
| `masters` | профиль мастера и его настройки | 0002, 0003, 0005, 0009, 0011, 0012 | PRF-01, SCH-01, TG-02, TG-01 | почти все функции |
| `services` | услуги мастера | 0002, 0011, 0012 | CAT-01 | CAT-01, PUB-01, PUB-02, BKG-01, BKG-02, SCH-03 |
| `working_hours` | рабочие интервалы по дням недели | 0002 | PRF-01, SCH-01 | SCH-01, SCH-03 |
| `time_off` | выходные и перерывы | 0002 | SCH-02 | SCH-02, SCH-03 |
| `bookings` | записи | 0002, 0003, 0006, 0009, 0014, 0017, 0018 | BKG-01, BKG-02, BKG-04, BKG-05, BKG-07, BKG-08, BKG-09, TG-03, TG-05, TG-01 | большинство функций |
| `client_notes` | старая копия заметки о клиенте | 0003 | CLI-03 | никто |
| `password_resets` | ссылки восстановления пароля | 0004 | AUTH-06, AUTH-04, AUTH-05 | AUTH-06 |
| `email_changes` | ссылки подтверждения нового email | 0004 | AUTH-05, AUTH-04, AUTH-06 | AUTH-05 |
| `master_photos` | фото работ | 0007 | PHO-01, PHO-02 | PHO-02, PUB-01 |
| `reviews` | отзывы клиентов | 0008, 0014 | REV-02, REV-03 | REV-01, REV-03, BKG-03, BKG-06, CLI-02 |
| `client_logins` | незавершённые входы клиента через Telegram | 0010 | ACC-01 | ACC-01 |
| `client_sessions` | сессии клиента | 0010 | ACC-01, ACC-02 | ACC-02, BKG-01 |
| `booking_messages` | сообщения чата по записи | 0013 | CHT-01, CHT-02 | CHT-01, CHT-02, CAB-01 |
| `booking_events` | журнал изменений записи | 0015, 0016 | BKG-01, BKG-02, BKG-04, BKG-05, BKG-07, BKG-08, BKG-09 | никто |
| `business_members` | роли пользователей в бизнесе | 0017 | PRF-01 | никто |
| `staff` | исполнители записей | 0017 | PRF-01 | BKG-01, BKG-02 (подзапрос при вставке) |
| `clients` | клиенты мастера | 0017 | BKG-01, BKG-02, CLI-03 | CLI-01, CLI-02, CLI-03 |
| `customers` | клиентский профиль аккаунта на всю платформу | 0018 | никто | никто |
| `schema_migrations` | применённые миграции | создаёт раннер | `db.RunMigrations` | `db.RunMigrations` |

Итого 20 таблиц: 19 из миграций и `schema_migrations`, которую создаёт раннер.

Другие объекты базы:

- расширение `btree_gist` (0002), нужно для ограничений `EXCLUDE` по `bigint` и диапазону времени;
- функция `set_updated_at()` (0014) и триггеры `BEFORE UPDATE` на `masters`, `services`, `client_notes` (0014), `staff`, `clients` (0017), `customers` (0018). На `bookings` триггера нет;
- представлений, процедур, последовательностей вне `BIGSERIAL` и партиций нет.

## ER-схемы

Схема разбита на четыре части. Таблица `masters` повторяется в частях, потому что почти всё ссылается на неё.

### Часть 1. Аккаунт и бизнес

```mermaid
erDiagram
  users ||--o| masters : "masters.user_id (UNIQUE), CASCADE"
  users ||--o{ password_resets : "user_id, CASCADE"
  users ||--o{ email_changes : "user_id, CASCADE"
  users ||--o{ business_members : "user_id, CASCADE"
  masters ||--o{ business_members : "master_id, CASCADE"
  masters ||--o{ staff : "master_id, CASCADE"
  users |o--o{ staff : "user_id, SET NULL"
  users ||--o| customers : "customers.user_id (UNIQUE), RESTRICT"
  users {
    bigint id PK
    text email UK
    text password_hash
    text locale
    int token_version
  }
  masters {
    bigint id PK
    bigint user_id FK,UK
    text slug UK
    text telegram_link_code UK
  }
  customers {
    bigint id PK
    bigint user_id FK,UK
  }
  business_members {
    bigint master_id PK,FK
    bigint user_id PK,FK
    text role
  }
  staff {
    bigint id PK
    bigint master_id FK
    bigint user_id FK
    text display_name
  }
  password_resets {
    bigint id PK
    bigint user_id FK
    text token_hash UK
  }
  email_changes {
    bigint id PK
    bigint user_id FK
    text token_hash UK
  }
```

### Часть 2. Страница мастера и график

```mermaid
erDiagram
  masters ||--o{ services : "master_id, CASCADE"
  masters ||--o{ working_hours : "master_id, CASCADE"
  masters ||--o{ time_off : "master_id, CASCADE"
  masters ||--o{ master_photos : "master_id, CASCADE"
  masters {
    bigint id PK
    text timezone
    int slot_step_min
    text schedule_template
    smallint cycle_on
    smallint cycle_off
    date cycle_start
  }
  services {
    bigint id PK
    bigint master_id FK
    int price
    int duration_min
    jsonb details
    jsonb translations
  }
  working_hours {
    bigint id PK
    bigint master_id FK
    smallint weekday
    time start_time
    time end_time
  }
  time_off {
    bigint id PK
    bigint master_id FK
    timestamptz starts_at
    timestamptz ends_at
  }
  master_photos {
    bigint id PK
    bigint master_id FK
    text storage_key UK
    int sort_order
  }
```

### Часть 3. Записи

```mermaid
erDiagram
  masters ||--o{ bookings : "master_id, CASCADE"
  services |o--o{ bookings : "service_id, SET NULL"
  clients ||--o{ bookings : "(client_id, master_id), NO ACTION"
  staff ||--o{ bookings : "(staff_id, master_id), NO ACTION"
  customers |o--o{ bookings : "customer_id, RESTRICT"
  masters ||--o{ clients : "master_id, CASCADE"
  bookings ||--o| reviews : "(booking_id, master_id), CASCADE"
  masters ||--o{ reviews : "master_id, CASCADE"
  bookings ||--o{ booking_messages : "booking_id, CASCADE"
  bookings ||--o{ booking_events : "booking_id, CASCADE"
  masters ||--o{ client_notes : "master_id, CASCADE"
  bookings {
    bigint id PK
    bigint master_id FK
    bigint staff_id FK
    bigint client_id FK
    bigint customer_id FK
    bigint service_id FK
    text status
    timestamptz starts_at
    timestamptz ends_at
    text cancel_token UK
    bigint telegram_chat_id
  }
  clients {
    bigint id PK
    bigint master_id FK
    text phone
    text note
  }
  customers {
    bigint id PK
    bigint user_id FK,UK
  }
  reviews {
    bigint id PK
    bigint booking_id FK,UK
    bigint master_id FK
    smallint rating
    text hidden_reason
  }
  booking_messages {
    bigint id PK
    bigint booking_id FK
    text author
    timestamptz read_at
  }
  booking_events {
    bigint id PK
    bigint booking_id FK
    text kind
    text actor
  }
  client_notes {
    bigint master_id PK,FK
    text client_phone PK
    text note
  }
```

### Часть 4. Кабинет клиента

У этих таблиц нет внешних ключей. Связь с записями логическая: по номеру телефона `client_sessions.phone` = `bookings.client_phone` и по чату Telegram.

```mermaid
erDiagram
  client_logins }o..o{ bookings : "phone = client_phone (без FK)"
  client_sessions }o..o{ bookings : "phone = client_phone (без FK)"
  client_logins {
    text code PK
    text secret_hash
    bigint chat_id
    text phone
    timestamptz confirmed_at
  }
  client_sessions {
    text token_hash PK
    text phone
    bigint chat_id
    timestamptz expires_at
  }
```

## Таблицы

Во всех таблицах `created_at timestamptz NOT NULL DEFAULT now()`, если не сказано иначе. Для краткости в таблицах полей это не повторяется.

### users

Аккаунт человека: email и пароль. Пока аккаунты заводят только мастера; по [ADR 0014](../../adr/0014-customers-on-accounts.md) тот же аккаунт станет и клиентом через `customers`.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` (`BIGSERIAL`) | нет | последовательность | PK `users_pkey` |
| `email` | `text` | нет | | UNIQUE `users_email_key` |
| `password_hash` | `text` | нет | | bcrypt |
| `created_at` | `timestamptz` | нет | `now()` | |
| `locale` | `text` | нет | `'ru'` | CHECK `users_locale_check`: `ky`, `ru`, `en` |
| `token_version` | `integer` | нет | `0` | |

- **Связи.** 1:0..1 с `masters` (через `masters.user_id UNIQUE`), 1:N с `password_resets`, `email_changes`, `business_members`, 1:N с `staff` через необязательный `staff.user_id`, 1:0..1 с `customers` (через `customers.user_id UNIQUE`).
- **Кто пишет.** Вставка: AUTH-01. Обновление `password_hash` и `token_version`: AUTH-04, AUTH-06. Обновление `email` и `token_version`: AUTH-05. Код в `handlers/auth.go`.
- **Кто читает.** AUTH-02 по email, AUTH-03 (`middleware/auth.go` читает `token_version` на каждый запрос кабинета), AUTH-04, AUTH-05, AUTH-06.
- **Жизненный цикл.** Создаётся при регистрации. API не удаляет пользователей и не меняет `locale` после регистрации.
- **Удаление.** Удаление строки вручную каскадом удалит профиль мастера и через него услуги, график, записи, клиентов, отзывы, фото (только строки, не файлы), чаты и журнал. В `staff.user_id` станет `NULL`. Пользователя с клиентским профилем удалить нельзя: `customers.user_id` с `RESTRICT`.
- **Инварианты.** Email хранится в нижнем регистре без пробелов по краям: так делает `normalizeEmail` в `handlers/auth.go`. Уникальность в базе чувствительна к регистру, поэтому инвариант держит только код. `token_version` растёт при каждой смене пароля или email и делает старые JWT недействительными (AUTH-03).
- **Риски.** Ручная вставка email в другом регистре создаст дубликат. Каскад от `users` удаляет историю записей без возможности восстановления (см. [decisions.md](decisions.md)).

### masters

Профиль мастера. Сейчас это и «бизнес», и единственный исполнитель ([ADR 0013](../../adr/0013-data-model-business.md)).

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `user_id` | `bigint` | нет | | UNIQUE `masters_user_id_key`, FK → `users(id)` ON DELETE CASCADE |
| `slug` | `text` | нет | | UNIQUE `masters_slug_key`, CHECK `masters_slug_check`: `^[a-z0-9][a-z0-9-]{1,38}[a-z0-9]$` |
| `display_name` | `text` | нет | | |
| `bio` | `text` | нет | `''` | |
| `phone` | `text` | нет | `''` | |
| `address` | `text` | нет | `''` | |
| `timezone` | `text` | нет | `'Asia/Bishkek'` | |
| `locale` | `text` | нет | `'ru'` | CHECK: `ky`, `ru`, `en` |
| `slot_step_min` | `integer` | нет | `15` | CHECK: 5, 10, 15, 20, 30, 60 |
| `booking_horizon_days` | `integer` | нет | `30` | CHECK 1–365 |
| `min_notice_min` | `integer` | нет | `60` | CHECK 0–10080 |
| `is_published` | `boolean` | нет | `true` | |
| `created_at`, `updated_at` | `timestamptz` | нет | `now()` | триггер `masters_set_updated_at` |
| `instagram` | `text` | нет | `''` | |
| `schedule_template` | `text` | нет | `'6/1'` | CHECK: `5/2`, `6/1`, `2/2`, `evening`, `custom` |
| `cycle_on`, `cycle_off` | `smallint` | да | | CHECK 1–14 |
| `cycle_start` | `date` | да | | |
| `telegram_chat_id` | `bigint` | да | | |
| `telegram_link_code` | `text` | да | | UNIQUE `masters_telegram_link_code_key` |
| `about` | `jsonb` | нет | `'{}'` | |
| `translations` | `jsonb` | нет | `'{}'` | |

Проверка `masters_cycle_complete`: `cycle_on`, `cycle_off` и `cycle_start` либо все `NULL`, либо все заданы.

- **Связи.** 1:N со всеми таблицами мастера: `services`, `working_hours`, `time_off`, `bookings`, `clients`, `staff`, `business_members`, `master_photos`, `reviews`, `client_notes`. Все с `ON DELETE CASCADE`.
- **Кто пишет.** PRF-01 (`INSERT … ON CONFLICT (user_id) DO UPDATE` в `handlers/master.go`), SCH-01 (`schedule_template`, `cycle_*` в `queries/schedule.sql`), TG-02 (`telegram_link_code`, `telegram_chat_id`), TG-01 (команда `/stop` обнуляет `telegram_chat_id`).
- **Кто читает.** Кабинет через `masterByUser`, публичные функции через `masterBySlug` (только `is_published = true`), график через `Settings`, уведомления и напоминания (`handlers/notify.go`).
- **Жизненный цикл.** Создаётся первым сохранением профиля (онбординг). Вместе с ним создаются рабочие часы Пн–Сб 10:00–19:00, строка `business_members` с ролью `owner` и строка `staff` (PRF-01). Через API не удаляется.
- **Инварианты.** Один профиль на пользователя. `slug` не входит в список зарезервированных `reservedSlugs` (`handlers/store.go`), это проверяет только код. На каждого мастера должна быть хотя бы одна строка `staff`, иначе вставка записи упадёт на `staff_id NOT NULL`. Этот инвариант держит только код PRF-01 и бэкфилл миграции 0017.
- **Риски.** `booking_horizon_days`, `min_notice_min` и `timezone` нельзя изменить через API, действуют значения по умолчанию ([GAP-02](../07-gaps.md)). `telegram_link_code` хранится открытым текстом. Один и тот же чат Telegram могут привязать несколько мастеров: уникальности на `telegram_chat_id` нет.

### services

Услуга мастера.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `name` | `text` | нет | | |
| `description` | `text` | нет | `''` | |
| `price` | `integer` | нет | | CHECK `price >= 0` |
| `duration_min` | `integer` | нет | | CHECK 5–720 |
| `is_active` | `boolean` | нет | `true` | |
| `sort_order` | `integer` | нет | `0` | |
| `created_at`, `updated_at` | `timestamptz` | нет | `now()` | триггер `services_set_updated_at` |
| `details` | `jsonb` | нет | `'{}'` | блоки описания (CAT-02) |
| `translations` | `jsonb` | нет | `'{}'` | переводы (CAT-04) |

Индекс `services_master_idx (master_id, sort_order, id)`.

- **Связи.** N:1 с `masters`. 1:N с `bookings` через `service_id` с `ON DELETE SET NULL`.
- **Кто пишет.** CAT-01 (`queries/catalog.sql`).
- **Кто читает.** CAT-01, PUB-01 (только `is_active`), PUB-02 (первые три услуги в описании превью), BKG-01 (только активные), BKG-02 (любые, `onlyActive=false`), SCH-03 (длительность).
- **Жизненный цикл.** Создаётся и удаляется мастером. Удаление физическое. Записи сохраняют снимок `service_name`, `price`, `duration_min`, а `service_id` становится `NULL`.
- **Инварианты.** Цена до 10 000 000 и длина названия до 100 символов проверяет только `catalog.Clean`; база ограничивает цену снизу нулём.
- **Риски.** После удаления услуги у прошлых записей нет связи с ней, и «записаться снова» во фронтенде работает только для существующих услуг (**вывод** из `ClientPage`, `MyPage`, которые подставляют `service_id`).

### working_hours

Рабочие интервалы мастера по дням недели. Время без часового пояса, читается в поясе `masters.timezone`.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `weekday` | `smallint` | нет | | CHECK 1–7 (1 = понедельник) |
| `start_time` | `time` | нет | | |
| `end_time` | `time` | нет | | CHECK `start_time < end_time` |

Индекс `working_hours_master_idx (master_id, weekday, start_time)`. Колонки `created_at` нет.

- **Кто пишет.** PRF-01 вставляет начальную неделю. SCH-01 удаляет всю неделю и вставляет заново в одной транзакции (`SaveWeek` в `store/postgres/schedule.go`).
- **Кто читает.** SCH-01, SCH-03.
- **Инварианты.** Интервалы одного дня не пересекаются. Это проверяет только `schedule.ValidateWeek`, ограничения в базе нет.
- **Конец дня.** Тип `time` в PostgreSQL принимает `24:00:00` (проверено запросом `SELECT '24:00'::time`). Интервал до полуночи хранится как `24:00`, и `EXTRACT(HOUR …)` даёт 1440 минут. Запрос `WorkingHours` (`queries/schedule.sql`) дополнительно читает `end_time = '00:00'` как 1440, но такую строку не пропустит проверка `start_time < end_time`. **Вывод:** эта ветка запроса не срабатывает. Поле выбора времени во фронтенде не умеет «24:00», поэтому `SchedulePage.tsx` показывает его как `23:59` и при сохранении отправляет обратно `24:00`.
- **Риски.** Пересекающиеся интервалы, вставленные мимо API, дадут дубли слотов.

### time_off

Выходные дни и перерывы. Хранятся как отрезки абсолютного времени.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `starts_at` | `timestamptz` | нет | | |
| `ends_at` | `timestamptz` | нет | | CHECK `starts_at < ends_at` |
| `reason` | `text` | нет | `''` | |
| `created_at` | `timestamptz` | нет | `now()` | |

Индекс `time_off_master_idx (master_id, ends_at)`.

- **Кто пишет.** SCH-02 (вставка и удаление, `queries/schedule.sql`).
- **Кто читает.** SCH-02 (будущие, `ends_at > now()`), SCH-03 (как занятое время вместе с записями).
- **Жизненный цикл.** Прошедшие отрезки не удаляются и копятся.
- **Инварианты.** Выходной может пересекаться с подтверждёнными записями: база это не запрещает, код при добавлении это не проверяет (**факт**, `schedule.Service.AddTimeOff` проверяет только порядок времён).
- **Риски.** Длина `reason` в базе и в API не ограничена, ограничение 100 символов есть только во фронтенде (`DayOffSheet`) и в пределах тела запроса 1 МБ.

### bookings

Запись клиента к мастеру. Центральная таблица.

| Поле | Тип | NULL | По умолчанию | Ограничения и смысл |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `service_id` | `bigint` | да | | FK → `services(id)` ON DELETE SET NULL |
| `service_name` | `text` | нет | | снимок услуги |
| `price` | `integer` | нет | | снимок |
| `duration_min` | `integer` | нет | | снимок |
| `client_name` | `text` | нет | | |
| `client_phone` | `text` | нет | | нормализованный номер |
| `client_note` | `text` | нет | `''` | комментарий клиента |
| `client_locale` | `text` | нет | `'ru'` | CHECK: `ky`, `ru`, `en`; язык уведомлений клиенту |
| `starts_at`, `ends_at` | `timestamptz` | нет | | CHECK `starts_at < ends_at` |
| `status` | `text` | нет | `'confirmed'` | CHECK: `confirmed`, `cancelled_client`, `cancelled_master`, `completed`, `no_show` |
| `cancel_token` | `text` | нет | | UNIQUE; 48 hex-символов, открытым текстом |
| `created_at`, `updated_at` | `timestamptz` | нет | `now()` | `updated_at` ставит код, триггера нет |
| `source` | `text` | нет | `'online'` | CHECK: `online`, `manual` |
| `master_message` | `text` | нет | `''` | текст мастера клиенту при отмене или переносе |
| `moved_from` | `timestamptz` | да | | время, выбранное клиентом, пока он не согласился с переносом |
| `telegram_chat_id` | `bigint` | да | | чат клиента для уведомлений |
| `reminded_24h_at`, `reminded_2h_at` | `timestamptz` | да | | когда отправлено напоминание |
| `staff_id` | `bigint` | нет | | FK `(staff_id, master_id)` → `staff(id, master_id)`, NO ACTION |
| `client_id` | `bigint` | нет | | FK `(client_id, master_id)` → `clients(id, master_id)`, NO ACTION |
| `customer_id` | `bigint` | да | | FK → `customers(id)` ON DELETE RESTRICT; вошедший клиент, который записался. Пока всегда `NULL` |

Индексы и ограничения:

| Имя | Определение | Зачем (по коду) |
|---|---|---|
| `bookings_pkey` | `(id)` | |
| `bookings_cancel_token_key` | UNIQUE `(cancel_token)` | поиск записи по ссылке клиента |
| `bookings_id_master_id_key` | UNIQUE `(id, master_id)` | цель составного FK из `reviews` |
| `bookings_master_time_idx` | `(master_id, starts_at)` | список записей мастера, занятое время |
| `bookings_master_phone_idx` | `(master_id, client_phone)` | осталось от поиска клиента по телефону до 0017 |
| `bookings_client_phone_idx` | `(client_phone, starts_at DESC)` | «Мои записи» по телефону (ACC-02) |
| `bookings_client_id_idx` | `(client_id, starts_at DESC)` | карточка клиента (CLI-02) |
| `bookings_customer_id_idx` | `(customer_id, starts_at DESC) WHERE customer_id IS NOT NULL` | записи клиента по аккаунту (будущие «Мои записи»), индекс FK |
| `bookings_service_idx` | `(service_id)` | `SET NULL` при удалении услуги без полного просмотра |
| `bookings_reminders_idx` | `(starts_at) WHERE status = 'confirmed' AND telegram_chat_id IS NOT NULL` | напоминания (TG-05) |
| `bookings_no_overlap` | `EXCLUDE USING gist (master_id WITH =, tstzrange(starts_at, ends_at) WITH &&) WHERE status = 'confirmed'` | нет двух подтверждённых записей мастера на одно время |
| `bookings_staff_no_overlap` | то же по `staff_id` | то же для исполнителя |

- **Связи.** N:1 с `masters`, `services` (необязательно), `clients`, `staff`, `customers` (необязательно). 1:0..1 с `reviews`. 1:N с `booking_messages`, `booking_events`.
- **Кто пишет.**
  - Вставка: BKG-01, BKG-02 через `InsertBooking` (`queries/booking.sql`). Тот же запрос создаёт или обновляет строку `clients`.
  - Статус: BKG-04, BKG-07 (`SetBookingStatus`).
  - Время: BKG-05 (`MoveBookingByMaster`), BKG-09 (`RescheduleBookingByClient`).
  - `moved_from`: BKG-05, BKG-08 (`AcceptBookingMove`), BKG-09.
  - `telegram_chat_id`: BKG-01 (из сессии клиента), TG-03 (`/start b_`), TG-01 (`/stop`).
  - `reminded_*`: TG-05; BKG-05 и BKG-09 сбрасывают их в `NULL`.
- **Кто читает.** BKG-03, BKG-06, CLI-01, CLI-02, ACC-02, CHT-01, CHT-02, REV-02, SCH-03 (`BusyPeriods`), TG-04, TG-05.
- **Жизненный цикл.** Создаётся в статусе `confirmed`. Переходы статусов описаны в [booking/README.md](../04-features/booking/README.md). Записи не удаляются через API.
- **Инварианты.**
  - Подтверждённые записи мастера не пересекаются (`bookings_no_overlap`). Это единственная защита от двойного бронирования в гонке: проверка слотов в коде читает базу вне транзакции записи (раздел «Защита от двойной записи»).
  - `staff_id` и `client_id` принадлежат тому же мастеру (составные FK).
  - `customer_id` глобальный, поэтому FK простой. Код его пока не ставит; старые записи не связываются с клиентами по телефону ([ADR 0014](../../adr/0014-customers-on-accounts.md)).
  - `ends_at = starts_at + duration_min` держит код (`booking.Service`), база это не проверяет.
  - `client_name` и `client_phone` в записи дублируют `clients.name` и `clients.phone` ([decisions.md](decisions.md)).
- **Риски.**
  - `cancel_token` хранится открытым текстом. Утечка дампа базы даёт доступ к управлению всеми записями.
  - `updated_at` ставит только часть запросов: `AcceptBookingMove` и обновления `telegram_chat_id` его не меняют. Напоминания используют `updated_at` в условии (TG-05).
  - Таблица растёт без архивации. Индексов по `status` нет, кроме частичного для напоминаний.

### client_notes

Старая таблица заметок о клиенте по паре «мастер, телефон». После 0017 заметка живёт в `clients.note`, а сюда пишется копия на время одного релиза ([ADR 0013](../../adr/0013-data-model-business.md), шаг 2).

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `master_id` | `bigint` | нет | | PK часть 1, FK → `masters(id)` ON DELETE CASCADE |
| `client_phone` | `text` | нет | | PK часть 2 |
| `note` | `text` | нет | `''` | |
| `updated_at` | `timestamptz` | нет | `now()` | триггер `client_notes_set_updated_at` |

- **Кто пишет.** CLI-03 (`SetClientNote`, тот же запрос, что пишет `clients.note`).
- **Кто читает.** Никто в текущем коде.
- **Жизненный цикл.** По плану ADR 0013 удаляется на шаге 3 после релиза. **В репозитории не подтверждено**, когда это произойдёт.

### password_resets

Ссылка восстановления пароля. В базе хранится только SHA-256 токена.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `user_id` | `bigint` | нет | | FK → `users(id)` ON DELETE CASCADE; индекс `password_resets_user_idx` |
| `token_hash` | `text` | нет | | UNIQUE |
| `expires_at` | `timestamptz` | нет | | через 1 час после создания |
| `used_at` | `timestamptz` | да | | |
| `created_at` | `timestamptz` | нет | `now()` | |

- **Кто пишет.** AUTH-06 создаёт и гасит. AUTH-04 и AUTH-05 гасят все открытые ссылки пользователя (`used_at = now()`).
- **Кто читает.** AUTH-06.
- **Жизненный цикл.** Строки не удаляются никогда, использованные и просроченные копятся.

### email_changes

Ссылка подтверждения нового email.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `user_id` | `bigint` | нет | | FK → `users(id)` ON DELETE CASCADE; индекс `email_changes_user_idx` |
| `new_email` | `text` | нет | | |
| `token_hash` | `text` | нет | | UNIQUE |
| `expires_at` | `timestamptz` | нет | | через 24 часа |
| `used_at` | `timestamptz` | да | | |
| `created_at` | `timestamptz` | нет | `now()` | |

- **Кто пишет.** AUTH-05 создаёт и гасит. AUTH-04 и AUTH-06 гасят открытые ссылки.
- **Кто читает.** AUTH-05.
- **Жизненный цикл.** Как у `password_resets`: строки не удаляются.
- **Инварианты.** `new_email` не проверяется на уникальность при создании ссылки, только при подтверждении (конфликт `users_email_key`). Подробно в [auth/change-email.md](../04-features/auth/change-email.md).

### master_photos

Метаданные фото. Сам файл лежит в хранилище по ключу `storage_key`.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `storage_key` | `text` | нет | | UNIQUE; вид `photos/<master_id>/<24 hex>.<jpg|png>` |
| `width`, `height` | `integer` | нет | | |
| `sort_order` | `integer` | нет | `0` | |
| `created_at` | `timestamptz` | нет | `now()` | |

Индекс `master_photos_master_idx (master_id, sort_order)`.

- **Кто пишет.** PHO-01 (вставка), PHO-02 (порядок, удаление).
- **Кто читает.** PHO-02, PUB-01.
- **Инварианты.** Не больше 20 фото на мастера: проверяется в транзакции с блокировкой строки `masters` (`FOR UPDATE`), в базе ограничения нет.
- **Риски.** Каскадное удаление строк не удаляет файлы. Удаление строки через API удаляет файл после коммита, и ошибка удаления файла только пишется в лог (PHO-02).

### reviews

Отзыв клиента по записи.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `booking_id` | `bigint` | нет | | UNIQUE `reviews_booking_id_key` |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `rating` | `smallint` | нет | | CHECK 1–5 |
| `text` | `text` | нет | `''` | |
| `reply` | `text` | нет | `''` | ответ мастера |
| `replied_at` | `timestamptz` | да | | |
| `hidden_reason` | `text` | да | | CHECK: `rude`, `personal`, `off_topic` |
| `created_at` | `timestamptz` | нет | `now()` | |

FK `reviews_booking_id_master_id_fkey (booking_id, master_id)` → `bookings(id, master_id)` ON DELETE CASCADE. Индекс `reviews_master_idx (master_id, id DESC)`.

- **Кто пишет.** REV-02 (вставка), REV-03 (ответ, скрытие).
- **Кто читает.** REV-01, REV-03, BKG-03, BKG-06 и CLI-02 (оценка в записи через `LEFT JOIN`), PUB-01.
- **Инварианты.** Один отзыв на запись. `master_id` отзыва совпадает с мастером записи (составной FK, миграция 0014). Окно в 30 дней и условие «визит состоялся» проверяет только код (REV-02).
- **Риски.** Длина `text` и `reply` в базе не ограничена, ограничение 1000 символов в коде.

### client_logins

Незавершённый вход клиента через Telegram (ACC-01).

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `code` | `text` | нет | | PK; открытый код из ссылки `t.me/<бот>?start=l_<code>` |
| `secret_hash` | `text` | нет | | SHA-256 секрета, который знает только браузер |
| `chat_id` | `bigint` | да | | чат, открывший ссылку |
| `phone` | `text` | да | | номер из контакта Telegram |
| `created_at` | `timestamptz` | нет | `now()` | |
| `confirmed_at` | `timestamptz` | да | | |

Частичный индекс `client_logins_chat_idx (chat_id) WHERE confirmed_at IS NULL`.

- **Кто пишет и читает.** ACC-01 (`handlers/client_account.go`).
- **Жизненный цикл.** Живёт 10 минут. Удаляется при выдаче сессии. Строки старше суток удаляются «попутно» при каждом новом входе (`StartClientLogin`).

### client_sessions

Сессия клиента. Токен в браузере, в базе его SHA-256.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `token_hash` | `text` | нет | | PK |
| `phone` | `text` | нет | | подтверждённый номер |
| `chat_id` | `bigint` | нет | | чат Telegram |
| `created_at` | `timestamptz` | нет | `now()` | |
| `expires_at` | `timestamptz` | нет | | через 90 дней |

- **Кто пишет.** ACC-01 (вставка), ACC-02 (удаление при выходе).
- **Кто читает.** ACC-02, BKG-01 (чат для напоминаний, если номер записи совпадает с номером сессии).
- **Жизненный цикл.** Просроченные удаляются попутно в `StartClientLogin`. Индекса по `expires_at` нет, поэтому эта очистка читает всю таблицу.

### booking_messages

Сообщения чата по записи.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | последовательность | PK |
| `booking_id` | `bigint` | нет | | FK → `bookings(id)` ON DELETE CASCADE |
| `author` | `text` | нет | | CHECK: `client`, `master` |
| `body` | `text` | нет | | CHECK длина 1–1000 |
| `created_at` | `timestamptz` | нет | `now()` | |
| `read_at` | `timestamptz` | да | | когда прочитала другая сторона |

Индексы `booking_messages_booking_idx (booking_id, id)` и частичный `booking_messages_unread_idx (booking_id) WHERE author = 'client' AND read_at IS NULL`.

- **Кто пишет.** CHT-01, CHT-02 (вставка; отметка прочтения при чтении).
- **Кто читает.** CHT-01, CHT-02, CAB-01 (счётчик непрочитанных через список чатов).
- **Риски.** Частичный индекс непрочитанных есть только для сообщений клиента. Непрочитанные сообщения мастера считаются без индекса (**вывод**: на стороне клиента счётчика нет, запрос не нужен).

### booking_events

Журнал изменений записи ([BKG-10](../04-features/booking/booking-history.md)).

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | `GENERATED ALWAYS AS IDENTITY` | PK |
| `booking_id` | `bigint` | нет | | FK → `bookings(id)` ON DELETE CASCADE |
| `actor` | `text` | нет | | CHECK: `master`, `client` |
| `from_status`, `to_status` | `text` | нет | | без CHECK |
| `message` | `text` | нет | `''` | |
| `created_at` | `timestamptz` | нет | `now()` | |
| `kind` | `text` | нет | | CHECK: `created`, `status`, `moved`, `accepted` |
| `from_starts_at`, `to_starts_at` | `timestamptz` | да | | для переносов |

Индекс `booking_events_booking_id_idx (booking_id, id)`.

- **Кто пишет.** Все изменения через `booking.Service` (BKG-01, BKG-02, BKG-04, BKG-05, BKG-07, BKG-08, BKG-09) в той же транзакции, что и изменение записи.
- **Кто читает.** Никто ([GAP-03](../07-gaps.md)).
- **Риски.** Изменения, которые идут мимо `booking.Service` (привязка Telegram, напоминания, `/stop`), в журнал не попадают.

### business_members

Кто из пользователей имеет доступ к бизнесу и с какой ролью. Этап expand [ADR 0013](../../adr/0013-data-model-business.md).

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `master_id` | `bigint` | нет | | PK часть 1, FK → `masters(id)` ON DELETE CASCADE |
| `user_id` | `bigint` | нет | | PK часть 2, FK → `users(id)` ON DELETE CASCADE; индекс `business_members_user_id_idx` |
| `role` | `text` | нет | | CHECK: `owner`, `admin`, `staff` |
| `created_at` | `timestamptz` | нет | `now()` | |

- **Кто пишет.** PRF-01 при создании профиля (`owner`). Миграция 0017 заполнила владельцев для существующих мастеров.
- **Кто читает.** Никто. Доступ в кабинет решает `masters.user_id`.

### staff

Исполнители записей. Сейчас у мастера ровно один.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | identity | PK; UNIQUE `staff_id_master_id_key (id, master_id)` |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `user_id` | `bigint` | да | | FK → `users(id)` ON DELETE SET NULL; частичный индекс `staff_user_id_idx` |
| `display_name` | `text` | нет | | |
| `is_active` | `boolean` | нет | `true` | |
| `sort_order` | `integer` | нет | `0` | |
| `created_at`, `updated_at` | `timestamptz` | нет | `now()` | триггер `staff_set_updated_at` |

Индекс `staff_master_id_idx (master_id, sort_order)`.

- **Кто пишет.** PRF-01: вставка при создании профиля, обновление `display_name` при правке.
- **Кто читает.** Только подзапрос в `InsertBooking`: первая строка по `id` для мастера.
- **Риски.** Если у мастера появится вторая строка `staff`, все новые записи всё равно пойдут на первую.

### clients

Клиенты мастера. Ключ — пара «мастер, телефон».

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | identity | PK; UNIQUE `clients_id_master_id_key (id, master_id)` |
| `master_id` | `bigint` | нет | | FK → `masters(id)` ON DELETE CASCADE |
| `phone` | `text` | нет | | UNIQUE `clients_master_id_phone_key (master_id, phone)` |
| `name` | `text` | нет | `''` | имя из последней записи |
| `note` | `text` | нет | `''` | заметка мастера |
| `created_at`, `updated_at` | `timestamptz` | нет | `now()` | триггер `clients_set_updated_at` |

- **Кто пишет.** BKG-01 и BKG-02 (`INSERT … ON CONFLICT (master_id, phone) DO UPDATE SET name`), CLI-03 (заметка).
- **Кто читает.** CLI-01, CLI-02, CLI-03.
- **Жизненный цикл.** Создаётся первой записью клиента. Не удаляется через API. Удалить клиента с записями нельзя из-за FK `NO ACTION` из `bookings`.
- **Инварианты.** Телефон хранится в нормализованном виде (`normalizePhone`, `handlers/store.go`). База формат не проверяет.
- **Риски.** Имя перезаписывается при каждой новой записи. Если клиент указал другое имя, прежнее теряется.

### customers

Клиентский профиль аккаунта, один на всю платформу ([ADR 0014](../../adr/0014-customers-on-accounts.md)). Этап expand: таблица есть, код в неё пока не пишет.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `id` | `bigint` | нет | identity | PK |
| `user_id` | `bigint` | нет | | UNIQUE `customers_user_id_key`, FK `customers_user_id_fkey` → `users(id)` ON DELETE RESTRICT |
| `created_at`, `updated_at` | `timestamptz` | нет | `now()` | триггер `customers_set_updated_at` |

- **Связи.** 1:1 с `users`, 1:N с `bookings` через необязательный `bookings.customer_id`.
- **Кто пишет.** Никто. Строки появятся с регистрацией клиентов.
- **Кто читает.** Никто.
- **Жизненный цикл.** Удалить профиль, на который ссылается запись, нельзя (`bookings_customer_id_fkey` с `RESTRICT`).
- **Инварианты.** Один профиль на аккаунт (`customers_user_id_key`). Один аккаунт может быть и клиентом, и мастером.
- **Риски.** В `users` обязательны `email` и `password_hash`, а клиент входит через Telegram по телефону: до регистрации клиентов это надо решить (ADR 0014, «Последствия»).

### schema_migrations

Создаётся раннером (`internal/db/db.go`), а не миграцией.

| Поле | Тип | NULL | По умолчанию | Ограничения |
|---|---|---|---|---|
| `name` | `text` | нет | | PK, имя файла |
| `applied_at` | `timestamptz` | нет | `now()` | |
| `checksum` | `text` | да | | SHA-256 текста файла; `NULL` у миграций, применённых до появления контрольных сумм |

## Транзакции и конкурентность

### Где открываются транзакции

| Место | Что внутри | Карточка |
|---|---|---|
| `booking.Service` через `BookingRepo.InTx` (`pgx.BeginFunc`) | блокировка записи `FOR UPDATE`, изменение, событие в `booking_events`, чтение результата | BKG-01, BKG-02, BKG-04, BKG-05, BKG-07, BKG-08, BKG-09 |
| `ScheduleRepo.SaveWeek` | обновление шаблона в `masters`, удаление и вставка `working_hours` | SCH-01 |
| `MasterHandler.PutProfile` (`handlers/master.go`) | upsert `masters`; при создании `working_hours`, `business_members`, `staff`; при правке `staff.display_name` | PRF-01 |
| `AuthHandler.setPassword` (`handlers/auth.go`) | гашение ссылки, смена пароля, рост `token_version`, гашение остальных ссылок | AUTH-04, AUTH-06 |
| `AuthHandler.ConfirmEmail` | гашение ссылки, смена email, рост `token_version`, гашение ссылок | AUTH-05 |
| `insertPhoto` (`handlers/photos.go`) | `FOR UPDATE` строки `masters`, подсчёт фото, вставка | PHO-01 |
| `OrderPhotos` | обновление `sort_order`, проверка количества | PHO-02 |
| `CheckClientLogin` (`handlers/client_account.go`) | `FOR UPDATE` строки входа, удаление входа, вставка сессии | ACC-01 |
| `db.RunMigrations` | по транзакции на файл, кроме файлов с `-- kaikio:no-transaction` | INF-01 |

Уровень изоляции везде по умолчанию, `READ COMMITTED` (**факт**: `pgx.BeginFunc` и `Begin` вызываются без опций).

### Защита от двойной записи

**Факт.** Свободное ли время, проверяется по слотам (`Slots.Fits`). В `booking.Service.Create` проверка идёт до открытия транзакции. В `RescheduleByClient` она вызывается внутри `InTx`, после блокировки строки, но `schedule.Service` читает через свой пул соединений, то есть вне транзакции записи и её снимка. В обоих случаях между проверкой и изменением время может занять другой запрос. Тогда вставка или обновление падает на `bookings_no_overlap` с кодом `23P01`, а `bookingErr` (`store/postgres/booking.go`) превращает его в `booking.ErrSlotTaken`, и клиент получает ответ 409 `slot_unavailable`.

**Факт.** Перенос мастером (`MoveByMaster`) не проверяет рабочие часы и выходные, но тоже упирается в `bookings_no_overlap`.

**Факт.** Ограничение не учитывает `time_off`: выходной и подтверждённая запись могут пересекаться в базе. Слоты для клиента выходные учитывают (SCH-03), а ручная запись и перенос мастером нет.

### Блокировки

- Строка записи блокируется `FOR UPDATE` перед любым изменением статуса или времени (`LockBookingForMaster`, `LockBookingByToken`). Два одновременных изменения одной записи выполняются по очереди, и второе видит результат первого.
- Строка `masters` блокируется при загрузке фото, чтобы два параллельных запроса не превысили лимит 20.
- Строка `client_logins` блокируется при проверке входа, чтобы сессия выдалась один раз.
- Рекомендательная блокировка `pg_try_advisory_lock(0x6b61696b696f)` не даёт двум процессам применять миграции одновременно.

### Без транзакций

**Факт.** Эти изменения из нескольких запросов идут без транзакции:

- чтение чата: отметка «прочитано» и выборка сообщений (`handlers/chat.go`, `messages`);
- `/stop` в боте: два отдельных `UPDATE` для `bookings` и `masters`;
- напоминания: `UPDATE … RETURNING` помечает записи, затем отправка идёт вне базы. Ошибка отправки не возвращает отметку (TG-05).

## Миграции

**Факт** (`internal/db/db.go`, `docs/database.md`):

1. Файлы `backend/migrations/*.sql` применяются при каждом старте API в порядке имён.
2. Раннер ждёт рекомендательную блокировку в цикле `pg_try_advisory_lock`, а не `pg_advisory_lock`. Комментарий в коде объясняет это тем, что сессия, ждущая внутри `pg_advisory_lock`, мешает `CREATE INDEX CONCURRENTLY`.
3. Таблица `schema_migrations` хранит имя и SHA-256 каждого файла. Изменённый после применения файл останавливает старт с ошибкой. Исправление — новая миграция.
4. Файл, применённый раньше, чем появились контрольные суммы, получает сумму текущего текста без проверки.
5. Файл с именем меньше последнего применённого применяется с предупреждением в журнале.
6. Применённая миграция без файла на диске даёт предупреждение.
7. Файл с первой строкой `-- kaikio:no-transaction` выполняется без транзакции. Остальные — каждый в своей транзакции вместе с записью в `schema_migrations`.
8. Отката миграций (down) нет.

**Факт.** Тесты `internal/db` проверяют: повторный запуск ничего не меняет, правка применённого файла останавливает запуск, у каждого внешнего ключа есть индекс, номера миграций не повторяются, бэкфилл 0017 корректен, 0018 не меняет старые записи и держит ограничения `customers` (`db_test.go`, `backfill_test.go`, `customers_test.go`).

**Вывод.** Подключение к базе и все миграции должны уложиться в общий контекст 30 секунд из `main.go`. Долгая миграция на большой таблице не даст API стартовать. Для таких изменений нужен `-- kaikio:no-transaction` и отдельный запуск (см. [06-scaling.md](../06-scaling.md)).

Хронология схемы:

| Миграция | Что добавила |
|---|---|
| 0001 | `users` |
| 0002 | `btree_gist`, `users.locale`, `masters`, `services`, `working_hours`, `time_off`, `bookings` с `bookings_no_overlap` |
| 0003 | `masters.instagram`, `bookings.source`, `client_notes`, индекс по телефону, нормализация старых номеров |
| 0004 | `users.token_version`, `password_resets`, `email_changes` |
| 0005 | шаблон графика и сменный цикл в `masters` |
| 0006 | `bookings.master_message`, `bookings.moved_from` |
| 0007 | `master_photos` |
| 0008 | `reviews` |
| 0009 | поля Telegram и напоминаний в `bookings` и `masters` |
| 0010 | `client_logins`, `client_sessions`, индекс `bookings_client_phone_idx` |
| 0011 | `services.details`, `masters.about` |
| 0012 | `translations` в `masters` и `services` |
| 0013 | `booking_messages` |
| 0014 | индексы на FK, составной FK отзывов, `set_updated_at` и триггеры |
| 0015 | `booking_events` |
| 0016 | `booking_events.kind`, `from_starts_at`, `to_starts_at` |
| 0017 | `business_members`, `staff`, `clients`; `bookings.staff_id`, `bookings.client_id`, `bookings_staff_no_overlap` |
| 0018 | `customers`; `bookings.customer_id` и `bookings_customer_id_idx` |

## Пределы роста

**Факт.** В схеме нет партиций, архивации и задач очистки, кроме попутной очистки `client_logins` и `client_sessions`.

| Таблица | Как растёт | Что ограничит первым (вывод) |
|---|---|---|
| `bookings` | на каждую запись | `ListClients` агрегирует все записи мастера без страниц; `GET /api/master/bookings` отдаёт до 370 дней без страниц |
| `booking_events` | 1–N строк на запись | только запись, чтения нет |
| `booking_messages` | на каждое сообщение | `ListChats` строит последнее сообщение и счётчик через `LATERAL`, ограничен 100 чатами |
| `time_off` | на каждый выходной | прошедшие не удаляются, но выборки идут по `ends_at` |
| `password_resets`, `email_changes` | на каждый запрос ссылки | не удаляются никогда |
| `client_sessions` | 1 на вход клиента | очистка без индекса по `expires_at` |
| `master_photos` | до 20 на мастера | лимит в коде |

Подробный разбор и план: [06-scaling.md](../06-scaling.md).
