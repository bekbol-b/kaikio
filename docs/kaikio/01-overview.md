# Обзор продукта

## Что такое Kaikio

**Факт** (`README.md`, лендинги). Kaikio — онлайн-запись к частным мастерам (барберы, бьюти-мастера) в Бишкеке. Мастер заводит страницу `kaikio.com/<slug>` с услугами, графиком, фото и отзывами и отправляет ссылку клиентам. Клиент выбирает услугу и время без регистрации. Мастер ведёт записи и клиентов в кабинете `app.kaikio.com`.

**Факт** (`frontend/landing/landing.js`). Пилот бесплатный: лендинг мастеров обещает предупредить о платном тарифе заранее. Оплаты, тарифов и биллинга в коде нет ([02-architecture.md](02-architecture.md), раздел 6).

**Факт** (миграция `0017`, [03-data/decisions.md](03-data/decisions.md), решение 10). В базе подготовлены бизнес, сотрудники и роли, но приложение работает в модели «один аккаунт — один мастер» ([GAP-04](07-gaps.md)).

## Роли

| Роль | Как опознаётся | Что может | Где описано |
|---|---|---|---|
| Посетитель | никак | смотреть лендинги и опубликованные страницы мастеров | [platform/landings.md](04-features/platform/landings.md), [public-page/](04-features/public-page/README.md) |
| Клиент с записью | знает `cancel_token` записи (ссылка `/b/<token>`) | смотреть, отменять и переносить запись, писать мастеру, оставлять отзыв, подключать напоминания в Telegram | [booking/](04-features/booking/README.md) |
| Клиент со входом | сессия после входа через Telegram | видеть все свои записи у всех мастеров по номеру телефона | [client-account/](04-features/client-account/README.md) |
| Мастер | JWT после входа по e-mail и паролю | всё в кабинете: профиль, услуги, график, записи, клиенты, отзывы, фото, чаты | [auth/](04-features/auth/README.md), [cabinet/](04-features/cabinet/README.md) |
| Администратор платформы | — | **Факт.** Такой роли в коде нет: ни маршрутов, ни поля роли у `users` | [07-gaps.md](07-gaps.md) |

## Хосты

| Адрес | Что открывается |
|---|---|
| `kaikio.com` | лендинг клиентов, `/pro` — лендинг мастеров, `/<slug>` — страница мастера, `/b/<token>` — запись, `/my` — кабинет клиента |
| `app.kaikio.com` | кабинет мастера, ставится как PWA |
| `staging.kaikio.com`, `app-staging.kaikio.com` | то же на staging |

Как один фронтенд обслуживает оба хоста: [02-architecture.md](02-architecture.md), раздел 5.1. Как окружения развёрнуты: [08-operations.md](08-operations.md).

## Разделы продукта

| Раздел | Что внутри | Карточек |
|---|---|---|
| [Аккаунт мастера](04-features/auth/README.md) | регистрация, вход, выход отовсюду, сброс пароля, смена e-mail и пароля | 6 |
| [Профиль мастера](04-features/profile/README.md) | имя, адрес страницы, контакты, язык страницы, публикация | 1 |
| [Услуги и тексты страницы](04-features/catalog/README.md) | услуги, описание мастера, блоки страницы, переводы | 4 |
| [График и слоты](04-features/schedule/README.md) | рабочие часы и сменный график, выходные, расчёт слотов | 3 |
| [Записи](04-features/booking/README.md) | онлайн и ручная запись, статусы, переносы, отмена, журнал | 10 |
| [Клиенты](04-features/clients/README.md) | база клиентов, карточка, заметка | 3 |
| [Отзывы](04-features/reviews/README.md) | показ, отзыв клиента, ответ и скрытие | 3 |
| [Фото работ](04-features/photos/README.md) | загрузка, порядок и удаление, раздача | 3 |
| [Чат по записи](04-features/chat/README.md) | переписка клиента и мастера | 2 |
| [Telegram](04-features/telegram/README.md) | бот, привязка мастера и записи, уведомления, напоминания | 5 |
| [Кабинет клиента](04-features/client-account/README.md) | вход через Telegram, «Мои записи» | 2 |
| [Публичная страница мастера](04-features/public-page/README.md) | страница записи, превью ссылки | 2 |
| [Кабинет мастера](04-features/cabinet/README.md) | каркас, «Сегодня», календарь, ссылка и настройка | 4 |
| [Платформа](04-features/platform/README.md) | языки, тема, PWA, лендинги | 3 |

Полный список функций со статусами: [00-index.md](00-index.md).

## Основной путь

1. Мастер регистрируется, заполняет профиль, услуги и график, публикует страницу ([cabinet/share-and-setup.md](04-features/cabinet/share-and-setup.md)).
2. Мастер отправляет ссылку клиентам.
3. Клиент записывается ([booking/online-booking.md](04-features/booking/online-booking.md)) и получает ссылку на запись.
4. Мастер узнаёт о записи в Telegram ([telegram/event-notifications.md](04-features/telegram/event-notifications.md)) и видит её в кабинете.
5. Клиент получает напоминания, если подключил Telegram ([telegram/reminders.md](04-features/telegram/reminders.md)).
6. После визита мастер отмечает статус, клиент оставляет отзыв ([reviews/leave-review.md](04-features/reviews/leave-review.md)).

## Стек

Таблица технологий и среда выполнения: [02-architecture.md](02-architecture.md), раздел 1. Решения по выбору стека: `docs/adr/0001`–`0004`.

## Словарь

Основной словарь продукта ведётся в `docs/domain.md` (раздел «Термины»). Здесь только термины, которых там нет, и расхождения.

| Термин | В коде | Что это |
|---|---|---|
| Кабинет | `frontend/web/src/pages/cabinet/` | интерфейс мастера на `app.kaikio.com` |
| Страница записи | `/b/:token`, `DonePage` | страница одной записи для клиента |
| Токен записи | `bookings.cancel_token` | 48 hex-символов, единственный ключ клиента к записи ([03-data/decisions.md](03-data/decisions.md), решение 6) |
| Снимок услуги | `bookings.service_name`, `price`, `duration_min` | данные услуги на момент записи ([03-data/decisions.md](03-data/decisions.md), решение 4) |
| Перенос мастером | `bookings.moved_from` | прежнее время, пока клиент не ответил ([booking/move-by-master.md](04-features/booking/move-by-master.md)) |
| Журнал записи | `booking_events` | история изменений записи ([booking/booking-history.md](04-features/booking/booking-history.md)) |
| Клиент (сущность) | `clients` | клиент мастера по телефону, с 0017 ([03-data/decisions.md](03-data/decisions.md), решение 9) |
| Клиентский профиль | `customers` | клиент как аккаунт `users`, один на все бизнесы, с 0018 ([ADR 0014](../adr/0014-customers-on-accounts.md)); пока не заполняется |
| Сессия клиента | `client_sessions` | вход в «Мои записи» через Telegram |
| Язык страницы | `masters.locale` | основной язык текстов мастера ([platform/languages.md](04-features/platform/languages.md)) |

**Факт.** До 2026-10-27 `docs/domain.md` в строке «Клиент» писал, что у клиента нет аккаунта и он хранится в `bookings.client_*`. Теперь там `clients` и `customers` (DOC-01 в [07-gaps.md](07-gaps.md)).
