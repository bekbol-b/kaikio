const TOKEN_KEY = "kaikio_token";
const $ = (sel, root = document) => root.querySelector(sel);
const $$ = (sel, root = document) => [...root.querySelectorAll(sel)];

const views = ["auth-view", "onboarding-view", "cabinet-view"];
let mode = "login";
let master = null;
let activeTab = "bookings";
let bookingRange = "upcoming";
let services = [];

function getToken() {
  try { return localStorage.getItem(TOKEN_KEY); } catch { return null; }
}
function setToken(v) {
  try { v ? localStorage.setItem(TOKEN_KEY, v) : localStorage.removeItem(TOKEN_KEY); } catch {}
}

async function api(path, options = {}) {
  const headers = { "Content-Type": "application/json", "X-Lang": lang };
  const token = getToken();
  if (token) headers.Authorization = `Bearer ${token}`;
  const res = await fetch(path, { ...options, headers });
  const data = res.status === 204 ? {} : await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.message || t("error_generic"));
    err.status = res.status;
    err.code = data.error;
    throw err;
  }
  return data;
}

function showView(id) {
  views.forEach((v) => ($("#" + v).hidden = v !== id));
  $("#logout-btn").hidden = id === "auth-view";
}

function showError(form, err) {
  const el = $(".error", form);
  el.textContent = err ? err.message : "";
  el.hidden = !err;
  const ok = $(".ok", form);
  if (ok) ok.hidden = true;
}

function flashOk(form) {
  const ok = $(".ok", form);
  if (!ok) return;
  ok.textContent = t("saved");
  ok.hidden = false;
  setTimeout(() => (ok.hidden = true), 2000);
}

const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

function publicURL(slug) {
  const host = location.hostname.endsWith("kaikio.com") ? "https://kaikio.com" : `${location.protocol}//${location.hostname}:3000`;
  return `${host}/${slug}`;
}

// --- Auth ---

function setMode(next) {
  mode = next;
  $$("#auth-view .tab").forEach((b) => b.classList.toggle("active", b.dataset.mode === mode));
  $("#submit-btn").textContent = t(mode);
  $("#auth-form").password.autocomplete = mode === "login" ? "current-password" : "new-password";
  showError($("#auth-form"), null);
}

$$("#auth-view .tab").forEach((b) => b.addEventListener("click", () => setMode(b.dataset.mode)));

$("#auth-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;
  showError(form, null);
  $("#submit-btn").disabled = true;
  try {
    const { token } = await api(`/api/${mode}`, {
      method: "POST",
      body: JSON.stringify({ email: form.email.value, password: form.password.value, locale: lang }),
    });
    setToken(token);
    form.reset();
    await boot();
  } catch (err) {
    showError(form, err);
  } finally {
    $("#submit-btn").disabled = false;
  }
});

$("#logout-btn").addEventListener("click", () => {
  setToken(null);
  master = null;
  setMode("login");
  showView("auth-view");
});

// --- Profile form (used for onboarding and the Profile tab) ---

function mountProfileForms() {
  $$(".profile-form-slot").forEach((slot) => {
    slot.replaceChildren($("#profile-form-tpl").content.cloneNode(true));
    const form = $("form", slot);
    form.addEventListener("submit", saveProfile);
    form.display_name.addEventListener("input", () => {
      if (!master && !form.slug.dataset.touched) form.slug.value = slugify(form.display_name.value);
    });
    form.slug.addEventListener("input", () => (form.slug.dataset.touched = "1"));
  });
}

const TRANSLIT = { а:"a",б:"b",в:"v",г:"g",д:"d",е:"e",ё:"e",ж:"zh",з:"z",и:"i",й:"y",к:"k",л:"l",м:"m",н:"n",ң:"ng",о:"o",ө:"o",п:"p",р:"r",с:"s",т:"t",у:"u",ү:"u",ф:"f",х:"h",ц:"ts",ч:"ch",ш:"sh",щ:"sch",ъ:"",ы:"y",ь:"",э:"e",ю:"yu",я:"ya" };
function slugify(s) {
  return s.toLowerCase().split("").map((c) => TRANSLIT[c] ?? c).join("")
    .replace(/[^a-z0-9]+/g, "-").replace(/^-+|-+$/g, "").slice(0, 40);
}

function fillProfileForms() {
  $$(".profile-form").forEach((form) => {
    form.display_name.value = master?.display_name ?? "";
    form.slug.value = master?.slug ?? "";
    form.phone.value = master?.phone ?? "";
    form.address.value = master?.address ?? "";
    form.bio.value = master?.bio ?? "";
    form.locale.value = master?.locale ?? lang;
    form.slot_step_min.value = String(master?.slot_step_min ?? 15);
    form.is_published.checked = master?.is_published ?? true;
  });
}

async function saveProfile(e) {
  e.preventDefault();
  const form = e.target;
  showError(form, null);
  try {
    master = await api("/api/master", {
      method: "PUT",
      body: JSON.stringify({
        display_name: form.display_name.value,
        slug: form.slug.value.trim().toLowerCase(),
        phone: form.phone.value,
        address: form.address.value,
        bio: form.bio.value,
        locale: form.locale.value,
        slot_step_min: Number(form.slot_step_min.value),
        is_published: form.is_published.checked,
      }),
    });
    fillProfileForms();
    if ($("#cabinet-view").hidden) await openCabinet();
    else { renderLink(); flashOk(form); }
  } catch (err) {
    showError(form, err);
  }
}

// --- Cabinet ---

function renderLink() {
  const a = $("#public-link");
  a.href = publicURL(master.slug);
  a.textContent = a.href.replace(/^https?:\/\//, "");
}

$("#copy-link").addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText($("#public-link").href);
    $("#copy-link").textContent = t("copied");
    setTimeout(() => ($("#copy-link").textContent = t("copy")), 1500);
  } catch {}
});

$$(".cabinet-tabs .tab").forEach((b) => b.addEventListener("click", () => openTab(b.dataset.tab)));

function openTab(name) {
  activeTab = name;
  $$(".cabinet-tabs .tab").forEach((b) => b.classList.toggle("active", b.dataset.tab === name));
  $$(".tab-panel").forEach((p) => (p.hidden = p.id !== "tab-" + name));
  ({ bookings: loadBookings, services: loadServices, schedule: loadSchedule, profile: fillProfileForms })[name]();
}

async function openCabinet() {
  showView("cabinet-view");
  renderLink();
  openTab(activeTab);
}

// --- Bookings ---

$$(".segmented button").forEach((b) => b.addEventListener("click", () => {
  bookingRange = b.dataset.range;
  $$(".segmented button").forEach((x) => x.classList.toggle("active", x === b));
  loadBookings();
}));

function ymd(d) {
  // Date in the master's timezone as YYYY-MM-DD.
  return new Intl.DateTimeFormat("en-CA", { timeZone: master.timezone }).format(d);
}

function fmtDate(iso, opts) {
  return new Intl.DateTimeFormat(INTL_LOCALE[lang], { timeZone: master.timezone, ...opts }).format(new Date(iso));
}

async function loadBookings() {
  const list = $("#bookings-list");
  const today = new Date();
  const params = bookingRange === "upcoming"
    ? { from: ymd(today), to: ymd(new Date(today.getTime() + 60 * 864e5)) }
    : { from: ymd(new Date(today.getTime() - 90 * 864e5)), to: ymd(today) };
  try {
    let items = await api(`/api/master/bookings?from=${params.from}&to=${params.to}`);
    const now = Date.now();
    items = bookingRange === "upcoming"
      ? items.filter((b) => new Date(b.ends_at) >= now)
      : items.filter((b) => new Date(b.ends_at) < now).reverse();
    renderBookings(items);
  } catch (err) {
    list.innerHTML = `<p class="error">${esc(err.message)}</p>`;
  }
}

function renderBookings(items) {
  const list = $("#bookings-list");
  if (!items.length) {
    list.innerHTML = `<p class="empty">${esc(t("no_bookings"))}</p>`;
    return;
  }
  let lastDay = "";
  list.innerHTML = items.map((b) => {
    const day = fmtDate(b.starts_at, { weekday: "long", day: "numeric", month: "long" });
    const header = day !== lastDay ? `<h3 class="day">${esc(day)}</h3>` : "";
    lastDay = day;
    const time = `${fmtDate(b.starts_at, { hour: "2-digit", minute: "2-digit" })}–${fmtDate(b.ends_at, { hour: "2-digit", minute: "2-digit" })}`;
    const actions = b.status === "confirmed" ? `
      <div class="actions">
        <button class="small" data-id="${b.id}" data-status="completed">${esc(t("mark_completed"))}</button>
        <button class="small" data-id="${b.id}" data-status="no_show">${esc(t("mark_no_show"))}</button>
        <button class="small danger" data-id="${b.id}" data-status="cancelled_master">${esc(t("cancel_booking"))}</button>
      </div>` : "";
    return `${header}
      <article class="card booking status-${b.status}">
        <div class="booking-main">
          <strong>${esc(time)}</strong>
          <span>${esc(b.service_name)} · ${b.price} ${esc(t("currency"))}</span>
        </div>
        <div>${esc(b.client_name)} · <a href="tel:${esc(b.client_phone)}">${esc(b.client_phone)}</a></div>
        ${b.client_note ? `<div class="muted">${esc(b.client_note)}</div>` : ""}
        <span class="badge">${esc(t("status_" + b.status))}</span>
        ${actions}
      </article>`;
  }).join("");
}

$("#bookings-list").addEventListener("click", async (e) => {
  const btn = e.target.closest("button[data-status]");
  if (!btn) return;
  if (btn.dataset.status === "cancelled_master" && !confirm(t("confirm_cancel"))) return;
  btn.disabled = true;
  try {
    await api(`/api/master/bookings/${btn.dataset.id}`, { method: "PATCH", body: JSON.stringify({ status: btn.dataset.status }) });
    loadBookings();
  } catch (err) {
    alert(err.message);
    btn.disabled = false;
  }
});

// --- Services ---

async function loadServices() {
  try {
    services = await api("/api/master/services");
    renderServices();
  } catch (err) {
    $("#services-list").innerHTML = `<p class="error">${esc(err.message)}</p>`;
  }
}

function renderServices() {
  const list = $("#services-list");
  if (!services.length) {
    list.innerHTML = `<p class="empty">${esc(t("no_services"))}</p>`;
    return;
  }
  list.innerHTML = services.map((s) => `
    <article class="card service ${s.is_active ? "" : "inactive"}">
      <div class="service-main">
        <strong>${esc(s.name)}</strong>${s.is_active ? "" : ` <span class="badge">${esc(t("hidden"))}</span>`}
        <div class="muted">${s.price} ${esc(t("currency"))} · ${s.duration_min} ${esc(t("minutes"))}</div>
        ${s.description ? `<div class="muted">${esc(s.description)}</div>` : ""}
      </div>
      <div class="actions">
        <button class="small" data-edit="${s.id}">${esc(t("edit"))}</button>
        <button class="small danger" data-delete="${s.id}">${esc(t("delete"))}</button>
      </div>
    </article>`).join("");
}

function resetServiceForm() {
  const form = $("#service-form");
  form.reset();
  form.id.value = "";
  form.is_active.checked = true;
  $("button[type=submit]", form).textContent = t("add_service");
  $(".js-cancel-edit", form).hidden = true;
  showError(form, null);
}

$("#services-list").addEventListener("click", async (e) => {
  const edit = e.target.closest("[data-edit]");
  const del = e.target.closest("[data-delete]");
  if (edit) {
    const s = services.find((x) => x.id === Number(edit.dataset.edit));
    const form = $("#service-form");
    form.id.value = s.id;
    form.name.value = s.name;
    form.price.value = s.price;
    form.duration_min.value = s.duration_min;
    form.description.value = s.description;
    form.is_active.checked = s.is_active;
    $("button[type=submit]", form).textContent = t("save");
    $(".js-cancel-edit", form).hidden = false;
    form.scrollIntoView({ behavior: "smooth" });
  }
  if (del && confirm(t("confirm_delete_service"))) {
    try {
      await api(`/api/master/services/${del.dataset.delete}`, { method: "DELETE" });
      loadServices();
    } catch (err) {
      alert(err.message);
    }
  }
});

$("#service-form .js-cancel-edit").addEventListener("click", resetServiceForm);

$("#service-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;
  showError(form, null);
  const id = form.id.value;
  const body = JSON.stringify({
    name: form.name.value,
    price: Number(form.price.value),
    duration_min: Number(form.duration_min.value),
    description: form.description.value,
    is_active: form.is_active.checked,
    sort_order: id ? services.find((s) => s.id === Number(id))?.sort_order ?? 0 : services.length,
  });
  try {
    await api(id ? `/api/master/services/${id}` : "/api/master/services", { method: id ? "PUT" : "POST", body });
    resetServiceForm();
    loadServices();
  } catch (err) {
    showError(form, err);
  }
});

// --- Schedule ---

let hoursByDay = {};

async function loadSchedule() {
  try {
    const s = await api("/api/master/schedule");
    hoursByDay = {};
    for (let d = 1; d <= 7; d++) hoursByDay[d] = [];
    s.working_hours.forEach((h) => hoursByDay[h.weekday].push({ start: h.start, end: h.end }));
    renderHours();
    renderTimeOff(s.time_off);
  } catch (err) {
    $("#hours-days").innerHTML = `<p class="error">${esc(err.message)}</p>`;
  }
}

function renderHours() {
  $("#hours-days").innerHTML = [1, 2, 3, 4, 5, 6, 7].map((d) => {
    const ivs = hoursByDay[d];
    const on = ivs.length > 0;
    return `
      <div class="day-row" data-day="${d}">
        <label class="check day-name"><input type="checkbox" class="js-day-on" ${on ? "checked" : ""}>${esc(t("weekdays")[d - 1])}</label>
        <div class="intervals">
          ${on ? ivs.map((iv, i) => `
            <div class="interval" data-i="${i}">
              <input type="time" class="js-start" value="${iv.start}" step="300" required> –
              <input type="time" class="js-end" value="${iv.end === "24:00" ? "23:59" : iv.end}" step="300" required>
              ${i > 0 ? `<button type="button" class="small js-remove" aria-label="remove">×</button>` : ""}
            </div>`).join("") + `<button type="button" class="link js-add">${esc(t("add_interval"))}</button>`
            : `<span class="muted">${esc(t("day_off"))}</span>`}
        </div>
      </div>`;
  }).join("");
}

function readHours() {
  $$(".day-row").forEach((row) => {
    const d = Number(row.dataset.day);
    hoursByDay[d] = $$(".interval", row).map((iv) => ({ start: $(".js-start", iv).value, end: $(".js-end", iv).value }));
  });
}

$("#hours-days").addEventListener("click", (e) => {
  const row = e.target.closest(".day-row");
  if (!row) return;
  const d = Number(row.dataset.day);
  if (e.target.closest(".js-add")) {
    readHours();
    const last = hoursByDay[d][hoursByDay[d].length - 1];
    hoursByDay[d].push({ start: last?.end ?? "14:00", end: "19:00" });
    renderHours();
  } else if (e.target.closest(".js-remove")) {
    readHours();
    hoursByDay[d].splice(Number(e.target.closest(".interval").dataset.i), 1);
    renderHours();
  }
});

$("#hours-days").addEventListener("change", (e) => {
  if (!e.target.classList.contains("js-day-on")) return;
  readHours();
  const d = Number(e.target.closest(".day-row").dataset.day);
  hoursByDay[d] = e.target.checked ? [{ start: "10:00", end: "19:00" }] : [];
  renderHours();
});

$("#hours-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;
  showError(form, null);
  readHours();
  const working_hours = [];
  for (let d = 1; d <= 7; d++) {
    hoursByDay[d].forEach((iv) => working_hours.push({ weekday: d, start: iv.start, end: iv.end === "23:59" ? "24:00" : iv.end }));
  }
  try {
    await api("/api/master/schedule/hours", { method: "PUT", body: JSON.stringify({ working_hours }) });
    flashOk(form);
  } catch (err) {
    showError(form, err);
  }
});

function renderTimeOff(items) {
  const list = $("#time-off-list");
  if (!items.length) {
    list.innerHTML = `<p class="muted">${esc(t("no_time_off"))}</p>`;
    return;
  }
  list.innerHTML = items.map((x) => {
    const lastDay = new Date(new Date(x.ends_at).getTime() - 1);
    const from = fmtDate(x.starts_at, { day: "numeric", month: "long" });
    const to = fmtDate(lastDay, { day: "numeric", month: "long" });
    return `<div class="time-off-item">
      <span>${esc(from === to ? from : `${from} – ${to}`)}${x.reason ? ` · ${esc(x.reason)}` : ""}</span>
      <button type="button" class="small danger" data-id="${x.id}">${esc(t("delete"))}</button>
    </div>`;
  }).join("");
}

$("#time-off-list").addEventListener("click", async (e) => {
  const btn = e.target.closest("button[data-id]");
  if (!btn) return;
  try {
    await api(`/api/master/time-off/${btn.dataset.id}`, { method: "DELETE" });
    loadSchedule();
  } catch (err) {
    alert(err.message);
  }
});

$("#time-off-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const form = e.target;
  showError(form, null);
  // Whole days in the master's timezone: [from 00:00, day after "to" 00:00).
  const end = new Date(form.to.value + "T00:00:00Z");
  end.setUTCDate(end.getUTCDate() + 1);
  try {
    await api("/api/master/time-off", {
      method: "POST",
      body: JSON.stringify({
        starts_at: form.from.value + "T00:00",
        ends_at: end.toISOString().slice(0, 10) + "T00:00",
        reason: form.reason.value,
      }),
    });
    form.reset();
    loadSchedule();
  } catch (err) {
    showError(form, err);
  }
});

// --- Boot ---

async function boot() {
  if (!getToken()) return showView("auth-view");
  try {
    master = await api("/api/master");
    fillProfileForms();
    await openCabinet();
  } catch (err) {
    if (err.code === "profile_required") {
      master = null;
      fillProfileForms();
      showView("onboarding-view");
    } else {
      setToken(null);
      showView("auth-view");
    }
  }
}

$$(".lang button").forEach((b) => b.addEventListener("click", () => {
  setLang(b.dataset.lang);
  setMode(mode);
  if (!$("#cabinet-view").hidden) openTab(activeTab);
  else if (!$("#onboarding-view").hidden) fillProfileForms();
}));

mountProfileForms();
setLang(lang);
if (new URLSearchParams(location.search).get("mode") === "register") setMode("register");
else setMode("login");
boot();
