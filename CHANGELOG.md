# Changelog

Все заметные изменения Kaikio. Формат — [Keep a Changelog](https://keepachangelog.com/ru/1.1.0/), версии — [SemVer](https://semver.org/lang/ru/).
Каждый PR добавляет строку в раздел «Unreleased» (Добавлено / Изменено / Исправлено / Удалено).

## [Unreleased]

### Добавлено

- Основа процесса: `CLAUDE.md` для агентов, `docs/` (архитектура, предметная область, процесс работы), ADR 0001–0005, этот CHANGELOG.
- CI на GitHub Actions: gofmt, `go vet`, Go-тесты с интеграционным тестом записи на Postgres, сборка фронта, Playwright smoke-тест страницы записи.
- `Makefile` с основными командами, шаблоны задач и PR.
- Ветка `stage` для staging: задачи мержатся в `stage`, выпуск — PR `stage` → `main`.

## [0.1.0] - 2026-10-24

### Добавлено

- Регистрация и вход мастера (email + пароль, JWT).
- Профиль мастера со слагом, услуги, рабочие часы с перерывами, отгулы.
- Расчёт свободных слотов с шагом, минимальным временем до записи и горизонтом.
- Публичная страница записи `kaikio.com/<slug>`, отмена записи клиентом по ссылке.
- Защита от двойной записи на уровне базы.
- Кабинет мастера на React + Vite + TypeScript (PWA), интерфейс и ошибки API на ky/ru/en.
- Лендинг, `docker compose` с Cloudflare Tunnel.

[Unreleased]: https://github.com/HelloPenguin35/kaikio/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/HelloPenguin35/kaikio/releases/tag/v0.1.0
