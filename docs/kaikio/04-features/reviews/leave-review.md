# REV-02. Отзыв клиента

## 1. Назначение

После визита клиент на странице своей записи ставит от 1 до 5 звёзд и, если хочет, пишет текст. Один отзыв на запись.

## 2. Доступ и условия вызова

- Знание `cancel_token` записи.
- `canReview`: запись `completed` или `confirmed`, которая уже закончилась, и с начала визита прошло меньше 30 дней.
- Отзыва по этой записи ещё нет.
- Лимитов частоты нет.

## 3. Точки входа

- API: `POST /api/public/bookings/{token}/review`, тело `{"rating", "text"}`.
- UI: `ReviewForm` на `/b/:token` ([BKG-06](../booking/client-booking-page.md)), виден при `can_review`. Поле текста появляется после выбора звёзд.
- Клиент узнаёт о возможности: по своей ссылке или из сообщения мастера в WhatsApp (`ReviewRow` в `BookingSheet`: текст на языке клиента со ссылкой `/b/<client_token>`, кнопка видна для прошедшего визита за последние 30 дней без отзыва).

## 4. Сценарий выполнения

1. Разбор тела, иначе 400 `invalid_body`. Текст обрезается по краям.
2. Оценка вне 1–5: 400 `rating_invalid`. Текст длиннее 1000: 400 `invalid_body`.
3. Запись по токену (`bookingCols`, с оценкой отзыва): нет, 404 `booking_not_found`.
4. Отзыв уже есть: 409 `review_exists`.
5. `canReview` ложно: 409 `review_not_allowed`.
6. `INSERT INTO reviews (booking_id, master_id, rating, text) SELECT … FROM bookings WHERE id`.
7. Нарушение уникальности `booking_id` (двойное нажатие): 409 `review_exists`.
8. 201 с данными страницы записи; в них `review` заполнен, `can_review = false`.

## 5. Реализация

- `PublicHandler.CreateReview`, `canReview`, `clientReview`, `maxReviewText`, `reviewWindow` в `backend/internal/handlers/reviews.go`; `pgCode`, `pgUniqueViolation` в `handlers/store.go`.
- Фронтенд: `ReviewForm` в `DonePage.tsx`, `StarInput` в `components/Stars.tsx`; `api.reviewClientBooking`. `ReviewRow` в `BookingSheet.tsx` для мастера.

## 6. Работа с данными

- Пишет `reviews` одной вставкой без транзакции. `master_id` берётся из записи; составной FK гарантирует совпадение ([03-data/schema.md](../../03-data/schema.md), `reviews`).
- Читает `bookings`, `reviews`.

## 7. Зависимости и побочные эффекты

- Отзыв сразу виден на странице мастера и в кабинете ([REV-01](public-reviews.md), [REV-03](moderate-reviews.md)); предварительной модерации нет.
- Оценка появляется в записи (`review_rating`) в кабинете ([BKG-03](../booking/master-bookings-list.md)) и в карточке клиента ([CLI-02](../clients/client-card.md)).
- Мастеру уведомление не отправляется.

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Тело не JSON | 400 `invalid_body` |
| Оценка вне 1–5 | 400 `rating_invalid` |
| Текст длиннее 1000 | 400 `invalid_body` |
| Неизвестный токен | 404 `booking_not_found` |
| Отзыв уже есть | 409 `review_exists` |
| Визит не состоялся, ещё не закончился или прошло 30 дней | 409 `review_not_allowed` |

- **Факт.** Неотмеченная прошедшая запись (`confirmed` после конца) открывает отзыв так же, как `completed`. Если клиент не пришёл, а мастер не отметил `no_show`, «отзыв» может оставить кто угодно со ссылкой.
- **Факт.** Окно считается от начала визита, а не от конца.
- **Факт.** Ручная запись тоже даёт право на отзыв, если мастер отправил клиенту ссылку.

## 9. Тестирование

- `TestReviews` (`internal/handlers/reviews_test.go`): до отзыва `can_review`; запись 40 дней назад и будущая не дают отзыва (409); оценки 0 и 6 дают 400; отзыв с обрезкой текста 201; второй отзыв 409.
- e2e `reviews.spec.ts`: клиент оценивает вчерашний визит по ссылке.
- Не найдено тестов на одновременную отправку (ветка `pgUniqueViolation`) и на `no_show`.

## 10. Расширение и безопасное изменение

- Окно 30 дней менять в `reviewWindow` и в `REVIEW_DAYS` (`BookingSheet.tsx`) одновременно.
- Уведомление мастеру о новом отзыве можно добавить новым событием `Notifier` ([TG-04](../telegram/event-notifications.md)).
- Если появится правка отзыва клиентом, решить, сбрасывать ли ответ мастера: сейчас ответ привязан к строке, а не к версии текста.
