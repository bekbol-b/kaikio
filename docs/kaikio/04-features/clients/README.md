# Клиенты

## Назначение и границы

Раздел описывает базу клиентов мастера: список с сегментами и поиском, карточку клиента с историей записей и личную заметку мастера. Клиент появляется в базе автоматически с первой записью, отдельно создать его нельзя.

Сами записи описаны в [booking](../booking/README.md). Кабинет клиента (вход через Telegram, «Мои записи») — это другая сторона, она описана в [client-account](../client-account/README.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| CLI-01 | Список клиентов и сегменты | [clients-list.md](clients-list.md) |
| CLI-02 | Карточка клиента | [client-card.md](client-card.md) |
| CLI-03 | Заметка о клиенте | [client-note.md](client-note.md) |

## Общий поток

```mermaid
flowchart LR
  B1[BKG-01 онлайн-запись] -- "INSERT … ON CONFLICT<br/>(master_id, phone): name" --> C[(clients)]
  B2[BKG-02 ручная запись] --> C
  C --- BK[(bookings.client_id)]
  C -- "ListClients: агрегаты" --> L["/clients: список, сегменты, поиск"]
  C -- "ListClients(phone) + ClientBookings" --> K["/clients/:phone: карточка, история"]
  K -- "PUT …/note" --> N["clients.note<br/>+ копия в client_notes"]
  K -- "Записать снова" --> NB[NewBookingSheet]
```

## Зависимости

- `internal/client`: `Service`, `Client`, `Repo`, `MaxNote` (ADR 0011, без HTTP и SQL).
- `internal/store/postgres/client.go`, `queries/client.sql`.
- Обработчики `ListClients`, `GetClient`, `PutClientNote` в `handlers/clients.go`.
- Таблицы `clients`, `bookings`, `client_notes`, `reviews`: [03-data/schema.md](../../03-data/schema.md).
- Модель «бизнес — клиент»: ADR 0013, [03-data/decisions.md](../../03-data/decisions.md).

## Вне раздела

- Создание, слияние, удаление и переименование клиента вручную: API нет.
- Импорт и экспорт базы: в коде нет.
- Рассылки клиентам: в коде нет. Кнопки WhatsApp и звонка открывают внешние приложения.

## Технические ограничения

- **Факт.** Клиент определяется телефоном. Один человек с двумя номерами — два клиента; два человека с одним номером — один клиент с последним введённым именем.
- **Факт.** Все показатели (визиты, сумма, неявки, последний визит, следующая запись) считаются на лету агрегатом по `bookings` при каждом запросе. Хранимых счётчиков нет.
- **Факт.** Визит — запись `completed` или `confirmed`, которая уже закончилась. Неотмеченная прошедшая запись считается визитом.
- **Факт.** Сегменты считаются только во фронтенде (`segment` в `ClientsPage.tsx`), сервер о них не знает.
