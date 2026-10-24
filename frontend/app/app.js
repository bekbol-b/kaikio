const TOKEN_KEY = "kaikio_token";

const ERRORS = {
  "valid email is required": "Введите корректный email",
  "password must be at least 8 characters": "Пароль должен быть не короче 8 символов",
  "email already registered": "Этот email уже зарегистрирован",
  "invalid email or password": "Неверный email или пароль",
};

const authView = document.getElementById("auth-view");
const profileView = document.getElementById("profile-view");
const form = document.getElementById("auth-form");
const submitBtn = document.getElementById("submit-btn");
const errorEl = document.getElementById("error");
const tabs = document.querySelectorAll(".tab");

let mode = "login";

async function api(path, options = {}) {
  const headers = { "Content-Type": "application/json" };
  const token = localStorage.getItem(TOKEN_KEY);
  if (token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(path, { ...options, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(ERRORS[data.error] || data.error || `Ошибка ${res.status}`);
    err.status = res.status;
    throw err;
  }
  return data;
}

function setMode(next) {
  mode = next;
  tabs.forEach((t) => t.classList.toggle("active", t.dataset.mode === mode));
  submitBtn.textContent = mode === "login" ? "Войти" : "Зарегистрироваться";
  form.password.autocomplete = mode === "login" ? "current-password" : "new-password";
  errorEl.hidden = true;
}

function showAuth() {
  profileView.hidden = true;
  authView.hidden = false;
}

function showProfile(user) {
  document.getElementById("profile-email").textContent = user.email;
  document.getElementById("profile-created").textContent =
    new Date(user.created_at).toLocaleDateString("ru-RU", { day: "numeric", month: "long", year: "numeric" });
  authView.hidden = true;
  profileView.hidden = false;
}

async function loadProfile() {
  if (!localStorage.getItem(TOKEN_KEY)) return showAuth();
  try {
    showProfile(await api("/api/me"));
  } catch {
    localStorage.removeItem(TOKEN_KEY);
    showAuth();
  }
}

tabs.forEach((t) => t.addEventListener("click", () => setMode(t.dataset.mode)));

form.addEventListener("submit", async (e) => {
  e.preventDefault();
  errorEl.hidden = true;
  submitBtn.disabled = true;
  try {
    const { token, user } = await api(`/api/${mode}`, {
      method: "POST",
      body: JSON.stringify({ email: form.email.value, password: form.password.value }),
    });
    localStorage.setItem(TOKEN_KEY, token);
    form.reset();
    showProfile(user);
  } catch (err) {
    errorEl.textContent = err.message;
    errorEl.hidden = false;
  } finally {
    submitBtn.disabled = false;
  }
});

document.getElementById("logout-btn").addEventListener("click", () => {
  localStorage.removeItem(TOKEN_KEY);
  setMode("login");
  showAuth();
});

if (new URLSearchParams(location.search).get("mode") === "register") setMode("register");
loadProfile();
