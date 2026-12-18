# Профиль мастера

## Назначение и границы

Профиль — строка `masters`: имя, адрес страницы `kaikio.com/<slug>`, контакты, тексты, основной язык, шаг слотов и публикация. Без профиля кабинет показывает только онбординг.

Внутри раздела только создание и правка профиля. Блоки «о мастере» и переводы описаны в [catalog](../catalog/README.md) (CAT-02, CAT-04), график в [schedule](../schedule/README.md), привязка Telegram в [telegram](../telegram/README.md), фото в [photos](../photos/README.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| PRF-01 | Создание и правка профиля, адрес страницы, публикация | [master-profile.md](master-profile.md) |

## Общий поток

```mermaid
flowchart TD
  A[Мастер вошёл] --> B[GET /api/master]
  B -- 404 profile_required --> C[Онбординг: ProfileForm без профиля]
  B -- 200 --> K[Кабинет]
  C --> D[PUT /api/master]
  D --> E{профиль есть?}
  E -- нет --> F[INSERT masters<br/>+ working_hours Пн–Сб 10–19<br/>+ business_members owner<br/>+ staff]
  E -- да --> G[UPDATE masters<br/>+ staff.display_name]
  F --> H[201]
  G --> I[200]
  H --> K
```

## Зависимости

- Таблицы `masters`, `working_hours`, `business_members`, `staff`: [03-data/schema.md](../../03-data/schema.md).
- Проверка блоков и переводов: `internal/content` ([CAT-02](../catalog/description-blocks.md), [CAT-04](../catalog/translations.md)).
- Нормализация телефона и Instagram: `normalizePhone`, `normalizeInstagram` в `handlers/store.go`.
- Решение о модели бизнеса: [03-data/decisions.md](../../03-data/decisions.md), решение 10.

## Вне раздела

- Смена часового пояса, горизонта записи и минимального времени до записи: API нет ([GAP-02](../../07-gaps.md)).
- Удаление профиля: API нет ([GAP-01](../../07-gaps.md)).
- Несколько профилей на один аккаунт: запрещено `masters.user_id UNIQUE`.

## Технические ограничения

- **Факт.** Профиль создаётся и меняется одним маршрутом `PUT /api/master` с `INSERT … ON CONFLICT (user_id) DO UPDATE`. Отличие вставки от обновления определяется по `xmax = 0`.
- **Факт.** Код по-прежнему в `internal/handlers` (старый код, [02-architecture.md](../../02-architecture.md)).
