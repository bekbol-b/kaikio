import { expect, test } from "@playwright/test";

// A master takes tomorrow off from the calendar, and clients stop seeing
// free times on that day.
test("master takes a day off from the calendar", async ({ page, request }) => {
  const slug = `e2e-off-${Date.now().toString(36)}`;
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
  // Every day 10–19, so tomorrow is a working day whatever the weekday.
  const week = [1, 2, 3, 4, 5, 6, 7].map((weekday) => ({ weekday, start: "10:00", end: "19:00" }));
  expect((await request.put("/api/master/schedule/hours", { headers, data: { template: "custom", working_hours: week } })).ok()).toBeTruthy();

  const tomorrow = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bishkek" }).format(new Date(Date.now() + 86_400_000));
  const slots = async () => {
    const res = await request.get(`/api/public/masters/${slug}/slots?service_id=${svc.id}&date=${tomorrow}`);
    return (await res.json()).days[0].slots.length;
  };
  expect(await slots()).toBeGreaterThan(0);

  await page.goto("/login");
  await page.evaluate((t) => localStorage.setItem("kaikio_token", t), token);
  await page.goto("/calendar");
  await page.locator(`[data-day="${tomorrow}"]`).click();
  await page.getByRole("button", { name: /Take the day off|Сделать выходным|Дем алыш кылуу/ }).click();
  await page.getByRole("button", { name: /^(Vacation|Отпуск|Өргүү)$/ }).click();
  await page.getByRole("button", { name: /Close booking|Закрыть запись|жазылууну жабуу/ }).click();

  await expect(page.getByText(/Not working|Не работаю|Иштебейм/)).toBeVisible();
  expect(await slots()).toBe(0);
});
