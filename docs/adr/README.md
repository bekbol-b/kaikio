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
