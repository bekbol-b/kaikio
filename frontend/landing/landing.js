// Shared script for the two landings: links to the right host and ky/ru/en texts.

(function () {
  var host = location.hostname;
  var port = location.port;
  var staging = host.indexOf("staging") !== -1 || port === "3100";
  var onKaikio = host === "kaikio.com" || /\.kaikio\.com$/.test(host);
  // kaikio.com -> app.kaikio.com, staging.kaikio.com -> app-staging.kaikio.com,
  // locally :3000 -> :3001 and :3100 -> :3101.
  var appOrigin = onKaikio
    ? staging ? "https://app-staging.kaikio.com" : "https://app.kaikio.com"
    : location.protocol + "//" + host + ":" + (staging ? 3101 : 3001);

  document.querySelectorAll("[data-app]").forEach(function (a) {
    a.href = appOrigin + a.getAttribute("data-app");
  });

  if (staging) {
    var badge = document.createElement("div");
    badge.className = "staging";
    badge.textContent = "staging";
    document.body.appendChild(badge);
  }

  var T = {
    ru: {
      title_c: "Kaikio: запись к мастеру без переписки",
      title_p: "Kaikio Pro: онлайн-запись для мастеров",
      for_clients: "Клиентам",
      my_bookings: "Мои записи",
      for_masters: "Мастерам",
      to_cabinet: "Войти",
      c_h1: "Запись к мастеру без переписки",
      c_lead: "Смотрите работы, выбирайте свободное время и записывайтесь за минуту. Не нужно ждать ответа в директе.",
      c_how: "Как записаться",
      c_s1: "Откройте страницу мастера",
      c_s1t: "По ссылке из Instagram, WhatsApp или по QR-коду в салоне.",
      c_s2: "Выберите услугу и время",
      c_s2t: "Видно цены, длительность и только свободные окна.",
      c_s3: "Готово",
      c_s3t: "Имя и номер, без регистрации. Отменить можно в один тап.",
      c_p1: "Бесплатно", c_p1t: "Для клиентов всегда",
      c_p2: "Без звонков", c_p2t: "Записаться можно и в два часа ночи",
      c_p3: "Напоминание", c_p3t: "В Telegram или в календаре телефона",
      c_p4: "Три языка", c_p4t: "Кыргызча, русский, английский",
      c_pro: "Вы мастер? Сделайте такую страницу бесплатно",
      demo_meta: "Брови и ресницы · Киевская",
      demo_free: "Свободно сегодня 15:30",
      demo_s1: "Оформление бровей", demo_s1t: "45 мин",
      demo_s2: "Ламинирование ресниц", demo_s2t: "1 ч 15 мин",
      demo_som: "сом",
      demo_cta: "Выбрать время",
      p_tag: "Бесплатно для первых мастеров",
      p_h1: "Онлайн-запись для мастеров Бишкека",
      p_lead: "Клиенты видят ваши услуги и сами выбирают свободное время. Без переписки в директе и накладок.",
      p_cta: "Создать страницу",
      p_note: "3 минуты. Клиентам ничего не нужно скачивать.",
      p_free_today: "Свободно сегодня",
      p_reviews: "Ваши клиенты",
      p_reviews_t: "база собирается сама",
      p_how: "Как это работает",
      p_s1: "Добавьте услуги",
      p_s1t: "Цены и длительность. График Пн–Сб 10–19 уже стоит, поправьте под себя.",
      p_s2: "Поставьте ссылку в Instagram",
      p_s2t: "kaikio.com/вашеимя в шапку профиля, в WhatsApp или QR на стойку.",
      p_s3: "Получайте записи",
      p_s3t: "Клиент выбирает свободное время, вы видите запись в телефоне.",
      p_p1: "Без накладок", p_p1t: "Два клиента не попадут на одно время",
      p_p2: "Ваш день", p_p2t: "Следующий клиент и свободные окна на одном экране",
      p_p3: "Клиентская база", p_p3t: "История визитов и заметки о каждом",
      p_p4: "Как приложение", p_p4t: "Ставится на главный экран телефона",
      p_pilot: "Пилот бесплатный",
      p_pilot_t: "Первые мастера пользуются бесплатно и помогают сделать сервис удобнее. О платном тарифе предупредим заранее."
    },
    ky: {
      title_c: "Kaikio: чеберге кат жазышпай эле жазылуу",
      title_p: "Kaikio Pro: чеберлер үчүн онлайн жазылуу",
      for_clients: "Кардарларга",
      my_bookings: "Менин жазылууларым",
      for_masters: "Чеберлерге",
      to_cabinet: "Кирүү",
      c_h1: "Чеберге кат жазышпай эле жазылыңыз",
      c_lead: "Иштерин көрүп, бош убакытты тандап, бир мүнөттө жазылыңыз. Директтен жооп күтүүнүн кереги жок.",
      c_how: "Кантип жазылуу керек",
      c_s1: "Чебердин барагын ачыңыз",
      c_s1t: "Instagram, WhatsApp шилтемеси же салондогу QR-код аркылуу.",
      c_s2: "Кызматты жана убакытты тандаңыз",
      c_s2t: "Баасы, узактыгы жана бош убакыттар гана көрүнөт.",
      c_s3: "Даяр",
      c_s3t: "Атыңыз жана номериңиз, каттоосуз. Бир басуу менен жокко чыгарсаңыз болот.",
      c_p1: "Акысыз", c_p1t: "Кардарлар үчүн дайыма",
      c_p2: "Чалуусуз", c_p2t: "Түнкү саат экиде да жазылса болот",
      c_p3: "Эскертүү", c_p3t: "Telegram аркылуу же телефондун календарында",
      c_p4: "Үч тил", c_p4t: "Кыргызча, орусча, англисче",
      c_pro: "Чебер болсоңуз, ушундай баракты акысыз жасап алыңыз",
      demo_meta: "Каштар жана кирпиктер · Киев көч.",
      demo_free: "Бүгүн 15:30 бош",
      demo_s1: "Каш жасалгалоо", demo_s1t: "45 мүн",
      demo_s2: "Кирпикти ламинациялоо", demo_s2t: "1 саат 15 мүн",
      demo_som: "сом",
      demo_cta: "Убакыт тандоо",
      p_tag: "Алгачкы чеберлер үчүн акысыз",
      p_h1: "Бишкектин чеберлери үчүн онлайн жазылуу",
      p_lead: "Кардарлар кызматтарыңызды көрүп, бош убакытты өздөрү тандашат. Директте кат жазышуусуз жана дал келбөөсүз.",
      p_cta: "Барак түзүү",
      p_note: "3 мүнөт. Кардарларга эч нерсе жүктөөнүн кереги жок.",
      p_free_today: "Бүгүн бош",
      p_reviews: "Кардарларыңыз",
      p_reviews_t: "база өзү чогулат",
      p_how: "Бул кантип иштейт",
      p_s1: "Кызматтарды кошуңуз",
      p_s1t: "Баасы жана узактыгы. Дш–Иш 10–19 графиги коюлган, өзүңүзгө ылайыктаңыз.",
      p_s2: "Шилтемени Instagram'га коюңуз",
      p_s2t: "kaikio.com/атыңыз профилдин башына, WhatsApp'ка же столго QR.",
      p_s3: "Жазылууларды алыңыз",
      p_s3t: "Кардар бош убакытты тандайт, сиз жазылууну телефондон көрөсүз.",
      p_p1: "Дал келбөөсүз", p_p1t: "Эки кардар бир убакытка жазылбайт",
      p_p2: "Сиздин күнүңүз", p_p2t: "Кийинки кардар жана бош убакыт бир экранда",
      p_p3: "Кардар базасы", p_p3t: "Ар биринин келүү тарыхы жана эскертмелер",
      p_p4: "Колдонмодой", p_p4t: "Телефондун башкы экранына коюлат",
      p_pilot: "Пилот акысыз",
      p_pilot_t: "Алгачкы чеберлер акысыз колдонуп, кызматты ыңгайлуу кылууга жардам беришет. Акы төлөнүүчү тариф тууралуу алдын ала эскертебиз."
    },
    en: {
      title_c: "Kaikio: book a master without the back-and-forth",
      title_p: "Kaikio Pro: online booking for masters",
      for_clients: "For clients",
      my_bookings: "My bookings",
      for_masters: "For masters",
      to_cabinet: "Sign in",
      c_h1: "Book a master without the back-and-forth",
      c_lead: "See their work, pick a free time and book in a minute. No waiting for a reply in DMs.",
      c_how: "How to book",
      c_s1: "Open the master's page",
      c_s1t: "From their Instagram, WhatsApp or the QR code at the salon.",
      c_s2: "Choose a service and a time",
      c_s2t: "Prices, duration and only the free times.",
      c_s3: "Done",
      c_s3t: "Name and number, no sign-up. Cancel in one tap.",
      c_p1: "Free", c_p1t: "Always, for clients",
      c_p2: "No calls", c_p2t: "Book even at 2 am",
      c_p3: "Reminders", c_p3t: "In Telegram or your phone's calendar",
      c_p4: "Three languages", c_p4t: "Kyrgyz, Russian, English",
      c_pro: "Are you a master? Get a page like this for free",
      demo_meta: "Brows and lashes · Kievskaya",
      demo_free: "Free today 15:30",
      demo_s1: "Brow shaping", demo_s1t: "45 min",
      demo_s2: "Lash lamination", demo_s2t: "1 h 15 min",
      demo_som: "som",
      demo_cta: "Choose a time",
      p_tag: "Free for the first masters",
      p_h1: "Online booking for Bishkek's masters",
      p_lead: "Clients see your services and pick a free time themselves. No DM back-and-forth, no double bookings.",
      p_cta: "Create your page",
      p_note: "3 minutes. Clients don't need to install anything.",
      p_free_today: "Free today",
      p_reviews: "Your clients",
      p_reviews_t: "the list builds itself",
      p_how: "How it works",
      p_s1: "Add your services",
      p_s1t: "Prices and duration. Mon–Sat 10–19 is already set, adjust it to yours.",
      p_s2: "Put the link in your Instagram",
      p_s2t: "kaikio.com/yourname in your bio, on WhatsApp or as a QR on your desk.",
      p_s3: "Get bookings",
      p_s3t: "The client picks a free time, you see the booking on your phone.",
      p_p1: "No double bookings", p_p1t: "Two clients can't take the same time",
      p_p2: "Your day", p_p2t: "Next client and free time on one screen",
      p_p3: "Client list", p_p3t: "Visit history and notes for each client",
      p_p4: "Like an app", p_p4t: "Add it to your phone's home screen",
      p_pilot: "The pilot is free",
      p_pilot_t: "The first masters use it for free and help us make it better. We'll tell you well in advance about a paid plan."
    }
  };

  var KEY = "kaikio_lang";
  function detect() {
    try {
      var saved = localStorage.getItem(KEY);
      if (T[saved]) return saved;
    } catch (e) {}
    var nav = (navigator.language || "").slice(0, 2).toLowerCase();
    return T[nav] ? nav : "ru";
  }

  function apply(lang) {
    var dict = T[lang];
    document.documentElement.lang = lang;
    document.querySelectorAll("[data-i18n]").forEach(function (el) {
      var v = dict[el.getAttribute("data-i18n")];
      if (v) el.textContent = v;
    });
    var title = document.body.getAttribute("data-title");
    if (title && dict[title]) document.title = dict[title];
    document.querySelectorAll(".langs button").forEach(function (b) {
      b.classList.toggle("on", b.getAttribute("data-lang") === lang);
    });
  }

  document.querySelectorAll(".langs button").forEach(function (b) {
    b.addEventListener("click", function () {
      var lang = b.getAttribute("data-lang");
      try { localStorage.setItem(KEY, lang); } catch (e) {}
      apply(lang);
      if (typeof paintButtons === "function") paintButtons();
    });
  });

  apply(detect());

  // Theme: follows the system until the visitor taps the button, which
  // switches light <-> dark. Shared with the booking pages.
  var THEME = "kaikio_theme";
  var LABELS = {
    ru: { dark: "Тёмная тема", light: "Светлая тема" },
    ky: { dark: "Караңгы тема", light: "Жарык тема" },
    en: { dark: "Dark theme", light: "Light theme" },
  };
  function current() {
    var t = document.documentElement.getAttribute("data-theme");
    if (t === "light" || t === "dark") return t;
    return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  }
  function paintButtons() {
    var mode = current();
    var l = LABELS[document.documentElement.lang] || LABELS.ru;
    var label = mode === "dark" ? l.light : l.dark; // what a tap does
    document.querySelectorAll(".theme-btn").forEach(function (b) {
      b.setAttribute("data-mode", mode);
      b.setAttribute("aria-label", label);
      b.title = label;
    });
  }
  document.querySelectorAll(".theme-btn").forEach(function (b) {
    b.addEventListener("click", function () {
      var next = current() === "dark" ? "light" : "dark";
      try { localStorage.setItem(THEME, next); } catch (e) {}
      document.documentElement.setAttribute("data-theme", next);
      paintButtons();
    });
  });
  paintButtons();
  var year = document.getElementById("year");
  if (year) year.textContent = new Date().getFullYear();
})();
