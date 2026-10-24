import { expect, test } from "@playwright/test";

// A client asks a question from their booking page; the master sees it in the
// cabinet, answers, and the client reads the answer.
test("client and master chat about a booking", async ({ browser, request }) => {
  const slug = `e2e-chat-${Date.now().toString(36)}`;
  const reg = await request.post("/api/register", {
    data: { email: `${slug}@example.com`, password: "nails-in-osh-2026" },
  });
  expect(reg.status()).toBe(201);
  const { token } = await reg.json();
  const headers = { Authorization: `Bearer ${token}` };
  expect(
    (await request.put("/api/master", { headers, data: { slug, display_name: "Aiza E2E", locale: "ru" } })).ok(),
  ).toBeTruthy();
  const svc = await (
    await request.post("/api/master/services", { headers, data: { name: "Маникюр", price: 800, duration_min: 60 } })
  ).json();
  const week = [1, 2, 3, 4, 5, 6, 7].map((weekday) => ({ weekday, start: "10:00", end: "19:00" }));
  expect((await request.put("/api/master/schedule/hours", { headers, data: { working_hours: week } })).ok()).toBeTruthy();
  const day = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bishkek" }).format(new Date(Date.now() + 2 * 86_400_000));
  const booked = await request.post(`/api/public/masters/${slug}/bookings`, {
    data: {
      service_id: svc.id,
      starts_at: new Date(`${day}T12:00:00+06:00`).toISOString(),
      client_name: "Бермет",
      client_phone: "+996 555 123 456",
    },
  });
  expect(booked.status()).toBe(201);
  const { cancel_token } = await booked.json();

  const client = await (await browser.newContext()).newPage();
  await client.goto("/login");
  await client.evaluate(() => localStorage.setItem("kaikio_lang", "ru"));
  await client.goto(`/b/${cancel_token}`);
  await client.getByRole("textbox", { name: "Сообщение" }).fill("Можно прийти с дочкой?");
  await client.getByRole("button", { name: "Отправить" }).click();
  await expect(client.getByText("Можно прийти с дочкой?")).toBeVisible();

  const master = await (await browser.newContext()).newPage();
  await master.goto("/login");
  await master.evaluate((t) => {
    localStorage.setItem("kaikio_token", t);
    localStorage.setItem("kaikio_lang", "ru");
  }, token);
  await master.goto("/");
  await master.getByRole("link", { name: "Сообщения: 1" }).click();
  await master.getByRole("link", { name: /Бермет/ }).click();
  await expect(master.getByText("Можно прийти с дочкой?")).toBeVisible();
  await master.getByRole("textbox", { name: "Сообщение" }).fill("Да, конечно");
  await master.getByRole("button", { name: "Отправить" }).click();
  await expect(master.getByText("Да, конечно")).toBeVisible();
  await master.goto("/");
  await expect(master.getByRole("link", { name: "Сообщения", exact: true })).toBeVisible();

  await client.reload();
  await expect(client.getByText("Да, конечно")).toBeVisible();
  await expect(client.getByText(/прочитано/)).toBeVisible();
});
