# Публичная страница мастера

## Назначение и границы

Раздел описывает страницу мастера `kaikio.com/<slug>`, которую мастер раздаёт клиентам: данные страницы из API, её экран и то, как сервер и nginx отдают её так, чтобы ссылка в мессенджерах показывала превью с именем мастера.

Шаги записи на этой странице описаны в [booking/online-booking.md](../booking/online-booking.md), слоты в [schedule/slots.md](../schedule/slots.md), отзывы в [reviews/public-reviews.md](../reviews/public-reviews.md), фото в [photos](../photos/README.md), переводы в [catalog/translations.md](../catalog/translations.md). Публикацию страницы (флаг `is_published`) и адрес (`slug`) задаёт профиль ([PRF-01](../profile/master-profile.md)).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| PUB-01 | Публичная страница мастера | [master-page.md](master-page.md) |
| PUB-02 | Превью ссылки и маршрутизация страниц | [link-preview.md](link-preview.md) |

## Общий поток

```mermaid
flowchart LR
  U["kaikio.com/&lt;slug&gt;"] --> NG{"nginx :80<br/>slug по regex?"}
  NG -- да --> PG["Go: GET /api/public/pages/&lt;slug&gt;"]
  PG -- "CachedShell: index.html<br/>из frontend:81 (ETag)" --> SH[index.html]
  PG -- "masterBySlug + услуги" --> PV["withPreview: title, description,<br/>og:title, og:description, og:url, lang"]
  PV --> HTML[HTML с превью]
  PG -. "5xx" .-> FB["nginx @app_index:<br/>статический index.html"]
  HTML --> SPA["React: BookPage"]
  FB --> SPA
  SPA -- "GET /api/public/masters/&lt;slug&gt;" --> API["GetMaster: профиль, услуги,<br/>фото, рейтинг, 3 отзыва"]
  API --> MH["MasterHome"]
```

## Зависимости

- `backend/internal/handlers/public.go` (`GetMaster`, `publicMaster`, `master`), `handlers/page.go` (`PageHandler`, `preview`, `withPreview`, `CachedShell`), `handlers/store.go` (`masterBySlug`, `slugRe`, `reservedSlugs`).
- `frontend/nginx.conf`, `frontend/api.inc`; `frontend/web/index.html` (исходные теги).
- Конфигурация `PUBLIC_URL`, `WEB_INDEX_URL` ([08-operations.md](../../08-operations.md)).
- Фронтенд: `pages/book/BookPage.tsx`, `MasterHome.tsx`, `ServiceView.tsx`, `Gallery.tsx`, `Reviews.tsx`.

## Вне раздела

- Свой домен мастера, темы оформления страницы, аватар: в коде нет.
- Каталог или поиск мастеров на kaikio.com: нет. Попасть на страницу можно только по ссылке.
- Аналитика посещений: в репозитории не найдена (поиск по `analytics`, `gtag`, `metrika` во `frontend/`).

## Технические ограничения

- **Факт.** Страница доступна, только если мастер опубликован (`is_published`). Скрытый мастер и неизвестный адрес дают одинаковый 404.
- **Факт.** Адрес мастера: 3–40 символов, латиница в нижнем регистре, цифры и дефис, без дефиса по краям. Правило одинаково в `slugRe` и в регулярном выражении nginx.
- **Факт.** Ответ `GetMaster` не кэшируется сервером. Открытие страницы — 4 запроса к базе (мастер, услуги, фото, рейтинг) плюс отзывы, и ещё запрос слотов на 7 дней для подсказки «свободно сегодня».
