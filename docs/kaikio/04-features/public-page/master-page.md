# PUB-01. Публичная страница мастера

## 1. Назначение

Клиент открывает ссылку мастера и видит, кто это, где принимает, сколько стоят услуги, ближайшее свободное время, фото работ и отзывы. Отсюда начинается запись.

## 2. Доступ и условия вызова

- Без аутентификации.
- Мастер опубликован: `masterBySlug` ищет `slug` (в нижнем регистре) с `is_published`.

## 3. Точки входа

- API: `GET /api/public/masters/{slug}`.
- UI: `/:slug` (`pages/book/BookPage.tsx` → `MasterHome.tsx`), без параметров `service` и `step`.

## 4. Сценарий выполнения

Сервер (`GetMaster`):

1. Мастер; нет — 404 `master_not_found`.
2. Активные услуги (`Catalog.List(…, onlyActive = true)`).
3. Фото (`listPhotos`).
4. Рейтинг (`ratingSummary`); меньше 3 отзывов — `average = null`.
5. Три последних отзыва в публичном виде ([REV-01](../reviews/public-reviews.md)).
6. 200 `publicMaster`: `slug`, `display_name`, `bio`, `about`, `translations`, `phone`, `address`, `instagram`, `timezone`, `locale`, `services`, `photos`, `rating`, `reviews`.

Фронтенд (`BookPage`, `MasterHome`):

1. Язык страницы — язык мастера, если клиент не выбрал свой (`chosenLang`). Тексты переводятся через `localize` ([CAT-04](../catalog/translations.md)).
2. Шапка: имя, адрес, буква-заглушка вместо фото.
3. Полоска «пилюль»:
   - «Свободно <день> <время>»: первый слот первой услуги за 7 дней (`NextFree`);
   - рейтинг и число отзывов, если есть средняя;
   - Instagram, 2ГИС по адресу, звонок.
4. О себе (`bio`), блоки `about` ([CAT-02](../catalog/description-blocks.md)).
5. Галерея (`Gallery`): лента фото с полноэкранным просмотром.
6. Услуги: название, длительность, цена; нажатие открывает услугу (`ServiceView`, `?service=<id>`).
7. Отзывы (`Reviews`).
8. Ссылка «Вы мастер?» на `/pro`.
9. Кнопка «Выбрать время»: при одной услуге сразу шаг времени, иначе прокрутка к услугам.

Неизвестный или скрытый мастер: экран `master_not_found` со спящей птицей.

## 5. Реализация

- `PublicHandler.GetMaster`, `publicMaster`, `PublicHandler.master` в `backend/internal/handlers/public.go:36`–`:113`; `masterBySlug` в `handlers/store.go:40`.
- Фронтенд: `BookPage.tsx`, `MasterHome.tsx` (`MasterHome`, `NextFree`), `ServiceView.tsx`, `Gallery.tsx`, `Reviews.tsx`, `blocks.ts`, `translations.ts`; `api.publicMaster`, `api.slots`. Кэш `["public-master", slug]`.

## 6. Работа с данными

- Читает `masters`, `services`, `master_photos`, `reviews`, `bookings` (для отзывов).
- Ничего не пишет.

## 7. Зависимости и побочные эффекты

- Содержимое задают [PRF-01](../profile/master-profile.md), [CAT-01](../catalog/manage-services.md)–[CAT-04](../catalog/translations.md), [PHO-01](../photos/upload-photo.md), [REV-01](../reviews/public-reviews.md).
- Подсказка «свободно» вызывает расчёт слотов ([SCH-03](../schedule/slots.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Мастер не найден или скрыт | 404 `master_not_found` |

- **Факт.** Телефон мастера отдаётся всем, кто знает адрес страницы, если мастер его указал.
- **Факт.** `NextFree` берёт только первую услугу по порядку. Если у неё нет слотов за 7 дней, а у других есть, подсказка не показывается.
- **Факт.** Без услуг страница открывается с текстом «нет услуг», кнопки «Выбрать время» нет.
- **Факт.** 2ГИС-ссылка всегда ищет в Бишкеке (`2gis.kg/bishkek`), независимо от пояса и адреса мастера.

## 9. Тестирование

- `GET /api/public/masters/{slug}` вызывают `TestReviews`, `TestPhotos`, `TestTranslations` и тест блоков в `blocks_test.go`: каждый проверяет свою часть ответа.
- `TestMasterPage` (`internal/handlers/page_test.go`): скрытая страница не найдена (через `pages/{slug}`).
- Не найдено отдельного теста на весь ответ `GetMaster` и на 404 `master_not_found` именно этого маршрута.
- e2e `booking.spec.ts`: страница мастера с услугой и слотами; `photos.spec.ts`, `reviews.spec.ts`, `translations.spec.ts`, `details.spec.ts` проверяют соответствующие блоки.

## 10. Расширение и безопасное изменение

- Новое поле страницы: `publicMaster` (сервер), тип `PublicMaster` (`api.ts`), `MasterHome`; если поле переводится — `models.MasterText` и `localize`.
- Кэширование ответа (на минуты) снизит нагрузку на базу, но изменения мастера станут видны с задержкой; кабинет сейчас сбрасывает только свой кэш `["public-master"]`.
- Город в ссылке 2ГИС зашит; при выходе за пределы Бишкека его нужно брать из профиля.
