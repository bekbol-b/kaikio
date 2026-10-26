# Отзывы

## Назначение и границы

Раздел описывает отзывы клиентов о визитах: как клиент ставит оценку и пишет текст, как отзывы и средняя оценка показываются на странице мастера и как мастер отвечает на отзыв или скрывает его текст.

Страница мастера целиком описана в [public-page/master-page.md](../public-page/master-page.md). Просьба об отзыве через WhatsApp из листа записи описана в [booking/status-by-master.md](../booking/status-by-master.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| REV-01 | Отзывы и рейтинг на публичной странице | [public-reviews.md](public-reviews.md) |
| REV-02 | Отзыв клиента | [leave-review.md](leave-review.md) |
| REV-03 | Ответ мастера и скрытие отзыва | [moderate-reviews.md](moderate-reviews.md) |

## Общий поток

```mermaid
flowchart LR
  V["визит: completed<br/>или confirmed после конца"] --> W{"прошло меньше<br/>30 дней от начала?"}
  W -- да --> F["/b/:token: ReviewForm"]
  F -- "POST …/review" --> R[(reviews)]
  R --> P["страница мастера:<br/>3 последних + все по 20"]
  R --> C["/reviews в кабинете"]
  C -- "PATCH: reply, hidden_reason" --> R
  M["мастер: ReviewRow в BookingSheet"] -. "просьба в WhatsApp<br/>со ссылкой /b/token" .-> F
```

## Зависимости

- Код целиком в `backend/internal/handlers/reviews.go`: константы, `Review`, `RatingSummary`, `canReview`, `listReviews`, `publicReview`, `shortName`, обработчики. Отдельного пакета и `store/postgres` для отзывов нет ([02-architecture.md](../../02-architecture.md)).
- Таблицы `reviews`, `bookings`: [03-data/schema.md](../../03-data/schema.md).
- Фронтенд: `components/Stars.tsx` (`Stars`, `StarInput`, `ReviewCard`, `fmtRating`), `pages/book/Reviews.tsx`, `pages/book/DonePage.tsx` (`ReviewForm`), `pages/cabinet/ReviewsPage.tsx`.

## Вне раздела

- Удаление отзыва мастером или клиентом: API нет. Мастер может только скрыть текст.
- Правка отзыва клиентом: API нет, второй отзыв на ту же запись отклоняется.
- Уведомление мастеру о новом отзыве: нет (**факт**: в `CreateReview` нет вызова `Notify`).
- Фото в отзывах, отзывы без записи: в коде нет.

## Технические ограничения

- **Факт.** Константы раздела: текст отзыва и ответа до 1000 символов (`maxReviewText`), страница 20 (`reviewsPage`), окно 30 дней от начала визита (`reviewWindow`), средняя на публичной странице от 3 отзывов (`minReviewsForAverage`).
- **Факт.** Средняя считает все отзывы, включая скрытые: скрытие убирает текст, а не оценку.
- **Факт.** Правило «визит состоялся» записано в нескольких местах отдельно: `canReview` (сервер), `ListClients` (SQL), `DonePage` и `ReviewRow` (фронтенд). Окно 30 дней продублировано в `ReviewRow` (`REVIEW_DAYS`).
- **Факт.** Кто знает ссылку на запись, может оставить отзыв. Подтверждения, что пишет сам клиент, нет.
