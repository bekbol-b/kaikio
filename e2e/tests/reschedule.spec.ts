import { expect, test } from "@playwright/test";

// A client moves their booking to another free time from their booking page.
test("client moves their booking", async ({ page, request }) => {
  const slug = `e2e-move-${Date.now().toString(36)}`;
  const reg = await request.post("/api/register", {
    data: { email: `${slug}@example.com`, password: "nails-in-osh-2026" },
  });
  const { token } = await reg.json();
  const headers = { Authorization: `Bearer ${token}` };
  expect((await request.put("/api/master", { headers, data: { slug, display_name: "Aiza E2E" } })).ok()).toBeTruthy();
  const svc = await (
    await request.post("/api/master/services", { headers, data: { name: "Manicure E2E", price: 800, duration_min: 60 } })
  ).json();
  const week = [1, 2, 3, 4, 5, 6, 7].map((weekday) => ({ weekday, start: "10:00", end: "19:00" }));
  expect((await request.put("/api/master/schedule/hours", { headers, data: { working_hours: week } })).ok()).toBeTruthy();

  const day = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bishkek" }).format(new Date(Date.now() + 2 * 86_400_000));
  const booked = await request.post(`/api/public/masters/${slug}/bookings`, {
    data: {
      service_id: svc.id,
      starts_at: new Date(`${day}T12:00:00+06:00`).toISOString(),
      client_name: "Bermet",
      client_phone: "+996 555 123 456",
    },
  });
  expect(booked.status()).toBe(201);
  const { cancel_token, starts_at } = await booked.json();

  await page.goto(`/b/${cancel_token}`);
  await page.getByRole("link", { name: /Move my booking|Перенести запись|Жазылууну которуу/ }).click();
  await page.getByText(/^\d{2}:\d{2}$/).first().click();
  await page.getByRole("button", { name: /Move to this time|Перенести на это время|Ушул убакытка которуу/ }).click();

  await expect(page).toHaveURL(new RegExp(`/b/${cancel_token}$`));
  const after = await (await request.get(`/api/public/bookings/${cancel_token}`)).json();
  expect(after.status).toBe("confirmed");
  expect(after.starts_at).not.toBe(starts_at);
});
