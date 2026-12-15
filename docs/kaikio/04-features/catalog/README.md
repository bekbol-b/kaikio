# Услуги и тексты страницы

## Назначение и границы

Раздел описывает, что мастер предлагает и как это описано для клиентов: список услуг с ценой и длительностью, необязательные блоки описания услуги и «о мастере», готовые шаблоны блоков и переводы текстов на другие языки.

Показ этих данных клиенту описан в [public-page](../public-page/README.md). Запись на услугу описана в [booking](../booking/README.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| CAT-01 | Управление услугами | [manage-services.md](manage-services.md) |
| CAT-02 | Блоки описания услуги и «о мастере» | [description-blocks.md](description-blocks.md) |
| CAT-03 | Шаблоны описаний услуг | [service-templates.md](service-templates.md) |
| CAT-04 | Переводы текстов мастера и услуг | [translations.md](translations.md) |

## Общий поток

```mermaid
flowchart LR
  E[ServicesPage: ServiceEditor] -- "шаблон (CAT-03)" --> E
  E -- "POST/PUT /api/master/services" --> H[handlers/master.go]
  H --> C[catalog.Service: Input.Clean]
  C -- "details" --> B[content.CleanBlocks]
  C -- "translations" --> T[content.CleanServiceTexts]
  C --> R[store/postgres CatalogRepo]
  R --> DB[(services)]
  DB --> P[GET /api/public/masters/slug]
  P --> L[localize: перевод вместо основного текста]
  L --> V[BookPage: MasterHome, ServiceView]
```

## Зависимости

- `internal/catalog`: правила услуги и интерфейс `Repo`.
- `internal/content`: ключи блоков, лимиты длины, проверка переводов. Используется и профилем ([PRF-01](../profile/master-profile.md)).
- `internal/store/postgres/catalog.go`, `queries/catalog.sql`: SQL через sqlc.
- Таблицы `services` и поля `masters.about`, `masters.translations`: [03-data/schema.md](../../03-data/schema.md).
- Решение хранить тексты в JSONB: [03-data/decisions.md](../../03-data/decisions.md), решение 8.

## Вне раздела

- Услуги для отдельных сотрудников, цена «от–до», категории услуг, фото услуги: в коде нет.
- Автоматический перевод: в коде нет. `docs/domain.md` («Переводы текстов мастера») откладывает его: нужен внешний сервис и отдельное решение (ADR).
- Каталог товаров и предзаказы: только в планах [ADR 0013](../../../adr/0013-data-model-business.md).

## Технические ограничения

- **Факт.** Ключи блоков и языков заданы дважды: в Go (`content.ServiceBlocks`, `content.AboutBlocks`) и в TypeScript (`blocks.ts`). Их нужно менять вместе.
- **Факт.** Порядок услуг хранится в `sort_order`, но экрана для перестановки услуг нет: новая услуга получает `sort_order` = число услуг (`ServiceEditor`, `nextOrder`).
- **Факт.** Длина основного названия и описания услуги на сервере не проверяется. Ограничения 100 и 500 символов есть только в полях формы и в проверке переводов.
