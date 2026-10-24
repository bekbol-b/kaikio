// UI strings for the master cabinet in Kyrgyz, Russian and English.
const LANG_KEY = "kaikio_lang";
const LANGS = ["ky", "ru", "en"];
const INTL_LOCALE = { ky: "ky-KG", ru: "ru-RU", en: "en-GB" };

const STRINGS = {
  ky: {
    login: "Кирүү", register: "Катталуу", email: "Email", password: "Сырсөз", logout: "Чыгуу",
    tab_bookings: "Жазылуулар", tab_services: "Кызматтар", tab_schedule: "График", tab_profile: "Профиль",
    onboarding_title: "Профилиңизди түзүңүз",
    onboarding_hint: "Кардарлар сиздин шилтемеңиз аркылуу жазылышат.",
    your_link: "Сиздин жазылуу шилтемеңиз", copy: "Көчүрүү", copied: "Көчүрүлдү",
    slug: "Шилтеме", display_name: "Атыңыз же салондун аты", bio: "Өзүңүз жөнүндө", phone: "Телефон",
    address: "Дарек", locale: "Кардарлар үчүн тил", slot_step: "Жазылуу кадамы", minutes: "мүн",
    published: "Барак ачык (кардарлар жазыла алат)", save: "Сактоо", saved: "Сакталды",
    upcoming: "Алдыдагы", past: "Өткөн", no_bookings: "Азырынча жазылуу жок",
    status_confirmed: "Ырасталды", status_cancelled_client: "Кардар жокко чыгарды",
    status_cancelled_master: "Сиз жокко чыгардыңыз", status_completed: "Келди", status_no_show: "Келген жок",
    mark_completed: "Келди", mark_no_show: "Келген жок", cancel_booking: "Жокко чыгаруу",
    confirm_cancel: "Бул жазылууну жокко чыгарасызбы?",
    service_name: "Аталышы", price: "Баасы, сом", duration: "Узактыгы, мүн", description: "Сүрөттөмө",
    active: "Жазылууга ачык", add_service: "Кызмат кошуу", edit: "Өзгөртүү", delete: "Өчүрүү",
    confirm_delete_service: "Кызматты өчүрөсүзбү? Мурунку жазылуулар сакталат.",
    no_services: "Кызмат кошуңуз, ошондо кардарлар жазыла алышат.", hidden: "жашырылган", cancel: "Жокко чыгаруу",
    working_hours: "Иш убактысы", day_off: "Дем алыш", add_interval: "+ тыныгуудан кийин",
    hours_hint: "Тыныгуу коюу үчүн күндү эки аралыкка бөлүңүз, мисалы 10:00–13:00 жана 14:00–19:00.",
    time_off: "Дем алыш күндөр жана өргүү", from: "Башталышы", to: "Аягы (кошо)", reason: "Себеби",
    add_time_off: "Кошуу", no_time_off: "Пландалган дем алыш жок",
    weekdays: ["Дүйшөмбү", "Шейшемби", "Шаршемби", "Бейшемби", "Жума", "Ишемби", "Жекшемби"],
    currency: "сом", error_generic: "Ката кетти",
  },
  ru: {
    login: "Вход", register: "Регистрация", email: "Email", password: "Пароль", logout: "Выйти",
    tab_bookings: "Записи", tab_services: "Услуги", tab_schedule: "График", tab_profile: "Профиль",
    onboarding_title: "Создайте профиль",
    onboarding_hint: "Клиенты будут записываться по вашей ссылке.",
    your_link: "Ваша ссылка для записи", copy: "Скопировать", copied: "Скопировано",
    slug: "Ссылка", display_name: "Ваше имя или название салона", bio: "О себе", phone: "Телефон",
    address: "Адрес", locale: "Язык для клиентов", slot_step: "Шаг записи", minutes: "мин",
    published: "Страница открыта (клиенты могут записываться)", save: "Сохранить", saved: "Сохранено",
    upcoming: "Предстоящие", past: "Прошедшие", no_bookings: "Записей пока нет",
    status_confirmed: "Подтверждена", status_cancelled_client: "Отменил клиент",
    status_cancelled_master: "Отменили вы", status_completed: "Пришёл", status_no_show: "Не пришёл",
    mark_completed: "Пришёл", mark_no_show: "Не пришёл", cancel_booking: "Отменить",
    confirm_cancel: "Отменить эту запись?",
    service_name: "Название", price: "Цена, сом", duration: "Длительность, мин", description: "Описание",
    active: "Доступна для записи", add_service: "Добавить услугу", edit: "Изменить", delete: "Удалить",
    confirm_delete_service: "Удалить услугу? Прошлые записи сохранятся.",
    no_services: "Добавьте услугу, чтобы клиенты могли записаться.", hidden: "скрыта", cancel: "Отмена",
    working_hours: "Часы работы", day_off: "Выходной", add_interval: "+ после перерыва",
    hours_hint: "Чтобы поставить перерыв, разбейте день на два интервала, например 10:00–13:00 и 14:00–19:00.",
    time_off: "Выходные дни и отпуск", from: "С", to: "По (включительно)", reason: "Причина",
    add_time_off: "Добавить", no_time_off: "Запланированных выходных нет",
    weekdays: ["Понедельник", "Вторник", "Среда", "Четверг", "Пятница", "Суббота", "Воскресенье"],
    currency: "сом", error_generic: "Что-то пошло не так",
  },
  en: {
    login: "Sign in", register: "Sign up", email: "Email", password: "Password", logout: "Sign out",
    tab_bookings: "Bookings", tab_services: "Services", tab_schedule: "Schedule", tab_profile: "Profile",
    onboarding_title: "Create your profile",
    onboarding_hint: "Clients will book through your link.",
    your_link: "Your booking link", copy: "Copy", copied: "Copied",
    slug: "Link", display_name: "Your name or salon name", bio: "About you", phone: "Phone",
    address: "Address", locale: "Language for clients", slot_step: "Booking step", minutes: "min",
    published: "Page is open (clients can book)", save: "Save", saved: "Saved",
    upcoming: "Upcoming", past: "Past", no_bookings: "No bookings yet",
    status_confirmed: "Confirmed", status_cancelled_client: "Cancelled by client",
    status_cancelled_master: "Cancelled by you", status_completed: "Came", status_no_show: "No-show",
    mark_completed: "Came", mark_no_show: "No-show", cancel_booking: "Cancel",
    confirm_cancel: "Cancel this booking?",
    service_name: "Name", price: "Price, som", duration: "Duration, min", description: "Description",
    active: "Open for booking", add_service: "Add service", edit: "Edit", delete: "Delete",
    confirm_delete_service: "Delete this service? Past bookings are kept.",
    no_services: "Add a service so clients can book.", hidden: "hidden", cancel: "Cancel",
    working_hours: "Working hours", day_off: "Day off", add_interval: "+ after a break",
    hours_hint: "To add a break, split the day into two intervals, e.g. 10:00–13:00 and 14:00–19:00.",
    time_off: "Days off and vacation", from: "From", to: "To (inclusive)", reason: "Reason",
    add_time_off: "Add", no_time_off: "No time off planned",
    weekdays: ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"],
    currency: "som", error_generic: "Something went wrong",
  },
};

function detectLang() {
  let saved = null;
  try { saved = localStorage.getItem(LANG_KEY); } catch {}
  if (LANGS.includes(saved)) return saved;
  const nav = (navigator.language || "").slice(0, 2).toLowerCase();
  return LANGS.includes(nav) ? nav : "ru";
}

let lang = detectLang();

function t(key) {
  return STRINGS[lang][key] ?? STRINGS.ru[key] ?? key;
}

function setLang(next) {
  lang = next;
  try { localStorage.setItem(LANG_KEY, next); } catch {}
  document.documentElement.lang = next;
  document.querySelectorAll("[data-i18n]").forEach((el) => (el.textContent = t(el.dataset.i18n)));
  document.querySelectorAll(".lang button").forEach((b) => b.classList.toggle("active", b.dataset.lang === next));
}
