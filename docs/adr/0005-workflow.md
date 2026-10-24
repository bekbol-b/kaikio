# 0005. Процесс: GitHub Issues, trunk-based, PR + CI, документация в репо

- Статус: Принято
- Дата: 2026-10-24

## Контекст

Один человек и несколько агентов Claude, которые работают параллельно и каждый раз начинают без памяти о прошлом.

## Варианты

- Задачи: GitHub Issues + Projects (рядом с кодом, агенты читают сами) / Linear / Notion.
- Ветки: trunk-based (короткие ветки в `main`) / GitFlow (develop, release — тяжело для одного).
- Документация: в репо в Markdown / в Notion (агенты не видят).

## Решение

- GitHub Issues с шаблонами и критериями готовности, доска GitHub Projects.
- Trunk-based: одна задача = одна ветка = один PR в `main`, squash, Conventional Commits, branch protection.
- CI на GitHub Actions: gofmt, vet, Go-тесты на Postgres, сборка фронта, Playwright smoke.
- `CLAUDE.md` (и `AGENTS.md`) как вход для агентов, `docs/` для архитектуры и правил, ADR для решений, `CHANGELOG.md` по Keep a Changelog.
- Отдельные плагины для мульти-агентной работы не ставим: параллельность дают отдельные треды и ветки, а безопасность — маленькие задачи и CI.

## Последствия

- Каждый PR обновляет CHANGELOG и docs, если меняет поведение.
- Позже, когда API вырастет, добавить `api/openapi.yaml` и генерацию типов для фронта.
