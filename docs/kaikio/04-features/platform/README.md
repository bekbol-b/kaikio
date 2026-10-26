# Платформа: языки, тема, PWA, лендинги

## Назначение и границы

Раздел описывает сквозные части интерфейса, которые не принадлежат одному разделу продукта: выбор языка (интерфейс, ошибки API, тексты для клиентов), светлую и тёмную тему, установку кабинета как приложения и два статических лендинга на kaikio.com.

Переводы текстов, которые пишет мастер, описаны в [catalog/translations.md](../catalog/translations.md). Тексты бота — в [telegram/event-notifications.md](../telegram/event-notifications.md). Маршрутизация nginx — в [public-page/link-preview.md](../public-page/link-preview.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| PLT-01 | Языки интерфейса и сообщений об ошибках | [languages.md](languages.md) |
| PLT-02 | Тема и установка как приложение (PWA) | [theme-and-pwa.md](theme-and-pwa.md) |
| PLT-03 | Лендинги kaikio.com и kaikio.com/pro | [landings.md](landings.md) |

## Общий поток

```mermaid
flowchart LR
  LS["localStorage: kaikio_lang, kaikio_theme"] --> APP["React (i18n.ts, theme.ts)"]
  LS --> LND["лендинги (landing.js)"]
  APP -- "X-Lang: язык интерфейса" --> API["Go API: i18n.FromRequest"]
  API -- "{error, message на языке запроса}" --> APP
  APP -- "locale в теле" --> DB[("users.locale, masters.locale,<br/>bookings.client_locale")]
  DB --> OUT["письма, Telegram, превью ссылки"]
  APP -- "только app-хост, prod" --> SW["service worker (vite-plugin-pwa)"]
```

## Зависимости

- Сервер: `backend/internal/i18n/i18n.go` (`Supported`, `FromRequest`, `T`, сообщения ошибок), `httpx.Error`.
- Фронтенд: `frontend/web/src/i18n.ts`, `locales/{ru,ky,en}.ts`, `theme.ts`, `components/ui.tsx` (`LangSwitch`, `ThemeButton`, `ThemeSwitch`, `HeaderTools`), `hosts.ts`, `vite.config.ts`, `main.tsx`, `index.html`.
- Лендинги: `frontend/landing/index.html`, `pro/index.html`, `landing.js`, `landing.css`; сборка в `frontend/Dockerfile`.

## Вне раздела

- Другие языки, кроме `ky`, `ru`, `en`: нет.
- Офлайн-режим кабинета с очередью действий: нет; service worker кэширует только файлы приложения.
- Системы управления контентом для лендингов: нет, тексты в `landing.js`.

## Технические ограничения

- **Факт.** Список языков задан в нескольких местах: `i18n.Supported` на сервере, `LANGS` во фронтенде, словари `landing.js`, `CHECK` в базе для `users.locale`, `masters.locale`, `bookings.client_locale`.
- **Факт.** Ключи трёх словарей фронтенда совпадают (411 в каждом при проверке скриптом); `en.ts` и `ky.ts` типизированы как `Strings` из `ru.ts`, поэтому расхождение остановит `tsc`.
- **Факт.** Все коды ошибок, которые обработчики передают в `httpx.Error`, есть в словаре сервера (58 кодов, проверка скриптом по `handlers/`, `middleware/`, `httpx/`). Отдельного теста на это в репозитории нет.
