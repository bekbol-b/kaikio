// Light or dark. Until the user picks one we follow the system ("system");
// the buttons only ever switch light <-> dark. The choice lives in
// localStorage and is applied as data-theme on <html>; index.html applies it
// before first paint too.
export type ThemeChoice = "system" | "light" | "dark";

const KEY = "kaikio_theme";

export function getTheme(): ThemeChoice {
  try {
    const v = localStorage.getItem(KEY);
    if (v === "light" || v === "dark") return v;
  } catch {
    // Storage can be blocked; fall back to the system theme.
  }
  return "system";
}

export function setTheme(choice: ThemeChoice) {
  try {
    if (choice === "system") localStorage.removeItem(KEY);
    else localStorage.setItem(KEY, choice);
  } catch {
    // Still apply it for this visit.
  }
  applyTheme(choice);
}

/** The theme on screen now: the saved one, else the system's. */
export function effectiveTheme(choice: ThemeChoice = getTheme()): "light" | "dark" {
  if (choice !== "system") return choice;
  return matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

/** Flip light <-> dark and remember it. Returns the new theme. */
export function toggleTheme(): "light" | "dark" {
  const next = effectiveTheme() === "dark" ? "light" : "dark";
  setTheme(next);
  return next;
}

export function applyTheme(choice: ThemeChoice = getTheme()) {
  const root = document.documentElement;
  if (choice === "system") root.removeAttribute("data-theme");
  else root.setAttribute("data-theme", choice);
  const dark = choice === "dark" || (choice === "system" && matchMedia("(prefers-color-scheme: dark)").matches);
  document.querySelector('meta[name="theme-color"]')?.setAttribute("content", dark ? "#121212" : "#ffffff");
}
