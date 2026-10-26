# Фото работ

## Назначение и границы

Раздел описывает галерею мастера: загрузку фото работ из кабинета, порядок и удаление, хранение файлов и их отдачу клиентам на странице мастера.

Показ галереи на странице мастера (`Gallery.tsx`) описан в [public-page/master-page.md](../public-page/master-page.md). Фото профиля (аватара) в коде нет.

## Функции

| ID | Функция | Карточка |
|---|---|---|
| PHO-01 | Загрузка фото | [upload-photo.md](upload-photo.md) |
| PHO-02 | Список, порядок и удаление фото | [manage-photos.md](manage-photos.md) |
| PHO-03 | Отдача фото | [serve-photo.md](serve-photo.md) |

## Общий поток

```mermaid
flowchart LR
  F[файл с телефона] -- "shrinkPhoto: JPEG ≤1600px,<br/>качество 0.85" --> U["POST /api/master/photos<br/>(multipart, поле photo)"]
  U -- "проверка: ≤20 шт, ≤8 МБ,<br/>JPEG/PNG по байтам, 200–6000px" --> S["storage.Disk.Put<br/>photos/&lt;master_id&gt;/&lt;24 hex&gt;.jpg"]
  S --> DB[(master_photos)]
  DB -- "listPhotos: sort_order, id" --> L["GET /api/master/photos<br/>и страница мастера"]
  L --> G["&lt;img src=/api/public/photos/key&gt;"]
  G --> SP["ServePhoto: Cache-Control immutable"]
  SP --> S
```

## Зависимости

- `backend/internal/handlers/photos.go`: константы, обработчики, `listPhotos`, `photoURL`, `insertPhoto`.
- `backend/internal/storage/storage.go`: интерфейс `Store` и реализация `Disk` (ADR 0008).
- Конфигурация: `PHOTOS_DIR` (по умолчанию `data/photos`; в compose том `photos` в `/data/photos`), [08-operations.md](../../08-operations.md).
- Таблица `master_photos`: [03-data/schema.md](../../03-data/schema.md).
- Фронтенд: `pages/cabinet/PhotosPage.tsx`, `photo.ts` (`shrinkPhoto`), `pages/book/Gallery.tsx`.

## Вне раздела

- Подписи к фото, привязка фото к услуге, видео: в коде нет.
- Облачное хранилище (Cloudflare R2): упомянуто в комментарии `storage.go` как возможное, не реализовано.
- Обработка изображений на сервере (уменьшение, превью, удаление метаданных): нет, файл хранится как пришёл.

## Технические ограничения

- **Факт.** Файлы лежат на локальном диске одного процесса (том Docker на Mac). Несколько экземпляров сервера не увидят файлы друг друга ([06-scaling.md](../../06-scaling.md)).
- **Факт.** Резервное копирование тома с фото в репозитории не описано ([GAP-05](../../07-gaps.md)).
- **Факт.** Файл и строка в базе пишутся и удаляются без общей транзакции. Возможны файлы без строки (сирота на диске) при сбое между шагами.
