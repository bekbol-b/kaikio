# Кабинет мастера

## Назначение и границы

Раздел описывает оболочку кабинета на `app.kaikio.com` и его общие экраны: каркас с навигацией и онбордингом, «Сегодня», календарь дня и недели, экран ссылки с QR-кодом и карточку шагов настройки. Это только фронтенд: данные приходят из API, описанного в других разделах.

Экраны отдельных разделов описаны там: записи и лист записи — [booking](../booking/README.md), клиенты — [clients](../clients/README.md), услуги — [catalog](../catalog/README.md), график — [schedule](../schedule/README.md), фото — [photos](../photos/README.md), отзывы — [reviews](../reviews/README.md), чаты — [chat](../chat/README.md), профиль — [profile](../profile/README.md), аккаунт — [auth](../auth/README.md).

## Функции

| ID | Функция | Карточка |
|---|---|---|
| CAB-01 | Каркас кабинета: вход, навигация, онбординг, счётчик непрочитанных | [layout.md](layout.md) |
| CAB-02 | Экран «Сегодня» | [today.md](today.md) |
| CAB-03 | Календарь и карточка записи | [calendar.md](calendar.md) |
| CAB-04 | Ссылка, QR-код и шаги настройки | [share-and-setup.md](share-and-setup.md) |

## Общий поток

```mermaid
flowchart TD
  A["app.kaikio.com/*"] --> T{"токен в localStorage?"}
  T -- нет --> L["/login"]
  T -- да --> M["GET /api/master"]
  M -- "401" --> L
  M -- "404 profile_required" --> O["Onboarding: ProfileForm"]
  M -- "200" --> CL["CabinetLayout: SideNav (≥1024px) или BottomNav"]
  CL --> TD["/ Сегодня"]
  CL --> CA["/calendar: DayCalendar или WeekView"]
  CL --> OT["/clients, /services, /profile, /schedule,<br/>/photos, /reviews, /share, /account, /messages"]
  TD & CA --> BS["BookingSheet"]
  TD & CA & OT --> NB["NewBookingSheet (один на кабинет)"]
```

## Зависимости

- `frontend/web/src/main.tsx` (маршруты, `QueryClient`, регистрация service worker), `pages/cabinet/*`, `components/ui.tsx`, `time.ts`, `hosts.ts`, `api.ts`.
- API: `GET /api/master`, `GET /api/master/bookings`, `GET /api/master/schedule`, `GET /api/master/services`, `GET /api/master/photos`, `GET /api/master/chats`.
- Решение о QR: [ADR 0006](../../../adr/0006-qr-code.md).

## Вне раздела

- Отчёты и статистика за период: в коде нет, есть только суммы дня на «Сегодня» и в календаре.
- Несколько сотрудников и переключение между ними: нет.
- Push-уведомления браузера: нет; уведомления идут через Telegram.

## Технические ограничения

- **Факт.** Данные обновляются опросом: записи на «Сегодня» и в календаре раз в минуту, чаты раз в 30 секунд, плюс при возврате фокуса на вкладку (`refetchOnWindowFocus: true`).
- **Факт.** Ширина «компьютера» — 1024 px и больше (`DESKTOP` в `components/ui.tsx`). От неё зависит не только вёрстка, но и набор экранов: календарь недели вместо ленты дней.
- **Факт.** Все расчёты дней, часов и свободного времени для экранов делаются в браузере по поясу мастера и часам устройства. Часть правил продублирована с сервером (`cycleWorks`, правило «визита»).
