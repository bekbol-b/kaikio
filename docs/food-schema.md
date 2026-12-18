# Предзаказ еды: схема базы (черновик)

Статус: на ревью у Бекбола. Основа: объём [food-v1.md](food-v1.md), правила схемы [database.md](database.md) («Правила для новой схемы»), аккаунты [ADR 0015](adr/0015-accounts-telegram-login.md), экран заказов [ADR 0017](adr/0017-order-screen-and-notifications.md). Оплата ([ADR 0016](adr/0016-venue-own-acquiring.md)) подключается позже отдельными таблицами, здесь только место для неё.

Общие правила, которые здесь не повторяются в каждой таблице: `id BIGINT GENERATED ALWAYS AS IDENTITY`, `created_at`, у изменяемых таблиц `updated_at`; у каждого внешнего ключа индекс; все данные бизнеса несут `business_id`, дочерние таблицы ссылаются составным ключом `(parent_id, business_id)`; статусы это `TEXT` + `CHECK`; цены в целых сомах `INT`. Аккаунт это `accounts.id UUID` из ADR 0015.

## Бизнес и точки

| Таблица | Колонки | Ограничения |
| --- | --- | --- |
| `businesses` | `slug`, `name`, `timezone` (по умолчанию `Asia/Bishkek`), `deleted_at` | `slug` UNIQUE |
| `business_members` | `business_id`, `account_id`, `role` | `role IN ('owner')` пока одна роль; UNIQUE `(business_id, account_id)` |
| `points` | `business_id`, `name`, `address`, `prep_min` (обычное время готовки, 15), `shift_starts_at TIME` (05:00), `scheduled_lead_min` (20), `window_limit` (NULL = без лимита), `paused_until`, `is_active` | `prep_min BETWEEN 1 AND 180`; `window_limit > 0` |
| `point_hours` | `point_id`, `business_id`, `weekday` (1 = пн), `opens_at TIME`, `closes_at TIME` | `closes_at <= opens_at` значит «после полуночи»; каскад от точки |
| `point_devices` | `point_id`, `business_id`, `name`, `token_hash`, `last_seen_at`, `revoked_at` | `token_hash` UNIQUE |
| `point_device_codes` | `point_id`, `business_id`, `code_hash`, `expires_at`, `used_at`, `created_by` | код на 10 минут, один раз |

Часовой пояс один на бизнес: точки в одном городе. Интервал `point_hours` относится к смене своего дня недели, даже если заканчивается после полуночи.

## Меню

| Таблица | Колонки | Ограничения |
| --- | --- | --- |
| `menu_categories` | `business_id`, `name JSONB`, `position` | |
| `menu_items` | `business_id`, `category_id`, `name JSONB`, `description JSONB`, `photo_key`, `price INT`, `prep_min` (NULL = как у точки), `position`, `is_active` | `price >= 0` |
| `option_groups` | `business_id`, `name JSONB`, `min_select`, `max_select` | `0 <= min_select <= max_select`, `max_select >= 1` |
| `options` | `group_id`, `business_id`, `name JSONB`, `price_delta INT`, `position`, `is_active` | `price_delta >= 0` |
| `menu_item_option_groups` | `item_id`, `group_id`, `business_id`, `position` | PK `(item_id, group_id)`; каскад от позиции |
| `point_stopped_items` | `point_id`, `item_id`, `business_id`, `stopped_at`, кто остановил | PK `(point_id, item_id)` |
| `point_stopped_options` | `point_id`, `option_id`, `business_id`, `stopped_at`, кто остановил | PK `(point_id, option_id)` |

- Группа опций своя у бизнеса и подключается к нескольким позициям: «Размер» один на всю шаурму.
- Позиции и опции не удаляются, а скрываются (`is_active = false`): на них ссылаются старые заказы.
- Тексты меню в `JSONB` по языкам: `{"ru": "Шаурма"}`. Заведение пишет на одном языке, переводы по желанию; показываем язык клиента, иначе первый заполненный.
- Своя цена у точки позже добавится таблицей `point_item_prices (point_id, item_id, price)` и такой же для опций. Цена в заказе всегда берётся одной функцией «цена позиции в точке», так что добавить её можно, не меняя заказы.

## Заказы

| Таблица | Колонки | Ограничения |
| --- | --- | --- |
| `orders` | `public_id UUID` (для ссылки), `business_id`, `point_id`, `account_id` (клиент), `customer_name`, `comment`, `pickup_kind`, `pickup_from`, `pickup_to`, `visible_at`, `shift_on DATE`, `number`, `status`, `total INT`, `delivered_at`, `ready_at`, `closed_at` | `pickup_kind IN ('asap', 'window')`; `char_length(comment) <= 140`; UNIQUE `(point_id, shift_on, number)`; `public_id` UNIQUE |
| `order_items` | `order_id`, `business_id`, `item_id`, `name JSONB` (снимок), `unit_price` (снимок), `quantity` | `quantity BETWEEN 1 AND 99`; `item_id` RESTRICT |
| `order_item_options` | `order_item_id`, `business_id`, `option_id`, `group_name JSONB`, `name JSONB`, `price_delta` (снимки) | каскад от позиции заказа |
| `order_events` | `order_id`, `business_id`, `from_status`, `to_status`, `source`, `device_id`, `account_id` | `source IN ('client', 'device', 'owner', 'timer', 'provider')`; только добавляется |
| `point_shift_counters` | `point_id`, `shift_on`, `last_number` | PK `(point_id, shift_on)` |

**Статусы** меняются только через таблицу переходов в коде, каждый переход пишется в `order_events`:

```
awaiting_payment → placed            (появится вместе с оплатой)
placed → delivered → ready → picked_up
                     ready → not_picked_up   (в конце смены)
placed → refunded                      (не доставлен вовремя)
delivered | ready → cancelled          (отменило заведение)
```

Пока оплаты нет, заказ создаётся сразу в `placed`. Когда появится оплата, перед ним встанет `awaiting_payment`, остальное не меняется.

**Номер заказа** берётся из `point_shift_counters` через `INSERT ... ON CONFLICT DO UPDATE SET last_number = last_number + 1 RETURNING`: два одновременных заказа не получат один номер, а UNIQUE на `orders` это гарантирует.

**Дата смены** (`shift_on`) вычисляется одной чистой функцией от времени заказа, часового пояса и `shift_starts_at` точки и сохраняется в заказе. Поменять правило = поменять функцию, старые заказы не трогаются.

**Время выдачи.** Для `asap` `pickup_from = pickup_to = сейчас + max(prep_min точки, самое долгое prep_min позиций)`. Для `window` получасовое окно. `visible_at` это когда заказ встаёт в очередь кухни: для `asap` сразу, для `window` `pickup_from − max(scheduled_lead_min, самое долгое prep_min позиций)`. Расчёт окон, `visible_at` и смены живёт в чистом пакете с табличными тестами, без базы.

**Лимит на окно**, если задан, проверяется при создании заказа в той же транзакции с блокировкой строки точки (`SELECT ... FOR UPDATE`), чтобы два заказа не прошли в последнее место.

**Стоп-лист и пауза** проверяются при создании заказа в той же транзакции. Ошибка возвращает, что именно недоступно, чтобы клиент убрал это из корзины.

## Уведомления

Telegram-сообщения идут через `outbox` (как в ADR 0013): запись создаётся в той же транзакции, что и переход заказа, отправляет фоновый воркер с повторами.

## Позже

- `payments`, `refunds`, `payment_accounts` по ADR 0016: суммы в тыйынах `BIGINT`, только добавляются.
- `point_item_prices`, `point_option_prices`.
- Роли кроме `owner`, приглашения сотрудников.

## Что проверить на ревью

1. Хватит ли `min_select`/`max_select` для всех опций в меню реального заведения (нужно меню пилотного места).
2. Тексты меню в JSONB по языкам, а не одной строкой: заведения в Бишкеке часто пишут меню на русском, но для ky/en нужна возможность перевода.
