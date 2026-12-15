import { expect, test } from "@playwright/test";

// On a computer the cabinet has a side menu, a week calendar and the client
// card beside the list.
test.use({ viewport: { width: 1440, height: 900 }, isMobile: false, hasTouch: false });

test("master works in the cabinet on a computer", async ({ page, request }) => {
  const slug = `e2e-desk-${Date.now().toString(36)}`;
  const reg = await request.post("/api/register", {
    data: { email: `${slug}@example.com`, password: "nails-in-osh-2026" },
  });
  expect(reg.status()).toBe(201);
  const { token } = await reg.json();
  const headers = { Authorization: `Bearer ${token}` };
  expect((await request.put("/api/master", { headers, data: { slug, display_name: "Aiza E2E" } })).ok()).toBeTruthy();
  const svc = await (
    await request.post("/api/master/services", { headers, data: { name: "Manicure E2E", price: 800, duration_min: 60 } })
  ).json();
  const week = [1, 2, 3, 4, 5, 6, 7].map((weekday) => ({ weekday, start: "10:00", end: "19:00" }));
  expect((await request.put("/api/master/schedule/hours", { headers, data: { template: "custom", working_hours: week } })).ok()).toBeTruthy();
  const tomorrow = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bishkek" }).format(new Date(Date.now() + 86_400_000));
  const booking = await request.post("/api/master/bookings", {
    headers,
    data: { service_id: svc.id, starts_at: `${tomorrow}T12:00`, client_name: "Nurai E2E", client_phone: "+996700412218", client_note: "" },
  });
  expect(booking.ok()).toBeTruthy();

  await page.goto("/login");
  await page.evaluate((t) => {
    localStorage.setItem("kaikio_token", t);
    localStorage.setItem("kaikio_lang", "ru");
  }, token);
  await page.goto("/calendar");

  // Tomorrow is in next week when today is Sunday.
  const sunday = new Intl.DateTimeFormat("en-US", { timeZone: "Asia/Bishkek", weekday: "short" }).format(new Date()) === "Sun";
  if (sunday) await page.getByRole("button", { name: "Следующая неделя" }).click();
  await page.getByRole("button", { name: /12:00, Nurai E2E/ }).click();
  const sheet = page.getByRole("dialog");
  await expect(sheet.getByText("+996 700 41 22 18")).toBeVisible();
  await page.keyboard.press("Escape");

  // The client opens beside the list, which stays on screen.
  await page.getByRole("navigation", { name: "Разделы кабинета" }).getByRole("link", { name: "Клиенты" }).click();
  await expect(page.getByText("Выберите клиента слева")).toBeVisible();
  await page.getByRole("link", { name: /Nurai E2E/ }).click();
  await expect(page.getByRole("heading", { name: "Nurai E2E" })).toBeVisible();
  await expect(page.getByRole("searchbox", { name: "Имя или номер" })).toBeVisible();
});
