# CAT-02. Блоки описания услуги и «о мастере»

## 1. Назначение

Необязательные тексты, которые клиент видит отдельными разделами на странице записи. У услуги пять блоков: что входит, для кого, сколько держится, как подготовиться, уход после. У мастера три: опыт, обучение, материалы.

## 2. Доступ и условия вызова

- Записываются в составе услуги ([CAT-01](manage-services.md)) и профиля ([PRF-01](../profile/master-profile.md)). Отдельных маршрутов нет.
- Читаются всеми через публичную страницу мастера ([PUB-01](../public-page/master-page.md)).

## 3. Точки входа

- API: поле `details` в `POST`, `PUT /api/master/services…`; поле `about` в `PUT /api/master`.
- UI: `DetailsEditor` в `pages/cabinet/ServicesPage.tsx` (кнопка «Добавить описание»); блоки `ABOUT_BLOCKS` в `components/ProfileForm.tsx`.
- Показ: `ServiceView.tsx` и `MasterHome.tsx` в `pages/book/`.

## 4. Сценарий выполнения

1. Мастер заполняет поля блоков. В форме каждое поле ограничено 500 символами (`MAX_BLOCK`).
2. Сервер вызывает `content.CleanBlocks(in, allowed)`:
   - обрезает пробелы;
   - отказывает, если ключ не из списка `allowed` или текст длиннее 500 символов (`MaxBlockText`, считаются руны);
   - выбрасывает пустые блоки.
3. Отказ превращается в 400 `details_invalid` (и для услуги, и для профиля).
4. Результат сохраняется целиком в `services.details` или `masters.about`. Если поле в запросе `null`, хранимое значение не меняется.
5. Страница записи показывает непустые блоки в порядке массива ключей.

Ключи:

| Где | Ключи (`content.go`, `blocks.ts`) |
|---|---|
| услуга | `includes`, `for_whom`, `lasts`, `prepare`, `aftercare` |
| мастер | `experience`, `education`, `materials` |

## 5. Реализация

- `ServiceBlocks`, `AboutBlocks`, `MaxBlockText`, `CleanBlocks`: `backend/internal/content/content.go`.
- Вызовы: `catalog.Input.Clean` (`backend/internal/catalog/catalog.go`), `PutProfile` (`backend/internal/handlers/master.go`).
- `jsonOrNull` в `backend/internal/handlers/blocks.go`: превращает отсутствующее поле `about` в SQL `NULL`, чтобы `COALESCE` в `PutProfile` сохранил прежнее значение.
- Фронтенд: `blocks.ts` (`SERVICE_BLOCKS`, `ABOUT_BLOCKS`, `MAX_BLOCK`, `hasBlocks`), подписи в `locales/*.ts` (`block.<ключ>`, `block_ph.<ключ>`).

## 6. Работа с данными

- `services.details jsonb`, `masters.about jsonb`, по умолчанию `{}`.
- Структура: объект «ключ блока → текст». Других уровней вложенности нет.
- По содержимому JSON ничего не ищется и не фильтруется ([03-data/decisions.md](../../03-data/decisions.md), решение 8).

## 7. Зависимости и побочные эффекты

- Переводы блоков хранятся отдельно, в `translations` ([CAT-04](translations.md)).
- Шаблоны заполняют блоки услуги в форме ([CAT-03](service-templates.md)).

## 8. Граничные случаи и ошибки

| Ситуация | Ответ |
|---|---|
| Неизвестный ключ | 400 `details_invalid` |
| Текст длиннее 500 символов | 400 `details_invalid` |
| Пустая строка | блок удаляется, ошибки нет |
| `details` не передан | хранимые блоки не меняются |

- **Факт.** Чтобы удалить все блоки, нужно передать пустой объект `{}`, а не пропустить поле.

## 9. Тестирование

- `TestCleanBlocks` (`internal/content/content_test.go`).
- `TestDescriptionBlocks` (`internal/handlers/blocks_test.go`): блоки профиля и услуги через API, отказ неизвестному блоку.
- e2e `details.spec.ts`: шаблон маникюра и блок «опыт» доходят до страницы записи.

## 10. Расширение и безопасное изменение

- Новый блок: добавить ключ в `content.go` и `blocks.ts`, подписи в три файла `locales`, при необходимости тексты шаблонов. Миграция не нужна.
- Удаление ключа сделает старые данные недопустимыми при следующем сохранении: `CleanBlocks` откажет, пока фронтенд присылает старый ключ. Нужно сначала очистить данные.
- Если понадобится форматирование (списки, ссылки), его придётся проверять на сервере: сейчас текст выводится как простой текст.
