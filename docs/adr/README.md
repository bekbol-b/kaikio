# Architecture Decision Records

Одна страница на решение, которое дорого отменить. Старые ADR не переписываются: если решение меняется, пишется новый ADR со статусом «Заменяет NNNN», а у старого статус меняется на «Заменён NNNN».

Новый ADR: скопировать [template.md](template.md) в `NNNN-короткое-имя.md` со следующим номером.

| № | Решение | Статус |
| --- | --- | --- |
| [0001](0001-go-backend.md) | Бэкенд на Go, стандартный `net/http` | Принято |
| [0002](0002-postgres.md) | PostgreSQL, защита от двойной записи в базе | Принято |
| [0003](0003-frontend-react.md) | Фронтенд на React + Vite + TypeScript, PWA | Принято |
| [0004](0004-hosting.md) | Хостинг на Mac через Cloudflare Tunnel, VPS перед пилотом | Принято |
| [0005](0005-workflow.md) | GitHub Issues, trunk-based, PR + CI, документация в репо | Принято |
| [0006](0006-qr-code.md) | QR-код страницы мастера на клиенте через `qrcode` | Принято |
| [0007](0007-account-security.md) | Письма через Resend, лимиты попыток в памяти, версия токена | Принято |
| [0008](0008-photo-storage.md) | Фото работ на диске за интерфейсом, R2 позже | Принято |
| [0009](0009-telegram-bot.md) | Telegram-бот через Bot API и long polling, без библиотеки | Принято |
| [0010](0010-client-login-telegram.md) | Вход клиента через Telegram-бота по своему номеру, без SMS и пароля | Принято |
| [0011](0011-backend-layers.md) | Слои бэкенда и пакеты по областям, sqlc, slog | Принято |
| [0012](0012-database-conventions.md) | Правила схемы базы и миграций | Принято |
| [0013](0013-data-model-business.md) | Модель данных: бизнес, сотрудники, клиенты | Принято |
| [0014](0014-customers-on-accounts.md) | Клиентский профиль `customers` на едином аккаунте `users` | Принято, уточняет 0013 |
| [0015](0015-accounts-telegram-login.md) | Аккаунты и вход в v2: только Telegram Login (OIDC) | Предложено |
| [0016](0016-venue-own-acquiring.md) | Предоплата заказа через эквайринг заведения, первый провайдер Freedom Pay KG | Предложено |
| [0017](0017-order-screen-and-notifications.md) | Экран заказов точки (опрос с подтверждением доставки) и уведомления через бота | Предложено |
| [0018](0018-db-access-sqlc-pgx-goose.md) | Работа с Postgres в v2: sqlc, pgx/v5, миграции goose | Предложено |
