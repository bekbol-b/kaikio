import { expect, test } from "@playwright/test";

// A master fills a new service from the manicure template and writes about
// their experience; a client sees both as sections on the booking page.
test("service details from a template reach the booking page", async ({ page, request }) => {
  const slug = `e2e-details-${Date.now().toString(36)}`;
  const reg = await request.post("/api/register", {
    data: { email: `${slug}@example.com`, password: "nails-in-osh-2026" },
  });
  expect(reg.status()).toBe(201);
  const { token } = await reg.json();
  const headers = { Authorization: `Bearer ${token}` };
  expect((await request.put("/api/master", { headers, data: { slug, display_name: "Aiza E2E" } })).ok()).toBeTruthy();

  await page.goto("/login");
  await page.evaluate((t) => {
    localStorage.setItem("kaikio_token", t);
    localStorage.setItem("kaikio_lang", "ru");
  }, token);
  await page.goto("/services");
  await page.getByRole("button", { name: "Добавить услугу" }).first().click();
  const sheet = page.getByRole("dialog");
  await sheet.getByLabel("Название", { exact: true }).fill("Маникюр с покрытием");
  await sheet.getByLabel("Цена, сом").fill("900");
  await sheet.getByRole("button", { name: "Добавить подробности" }).click();
  await sheet.getByRole("button", { name: "Маникюр", exact: true }).click();
  const lasts = sheet.getByRole("textbox", { name: "Сколько держится", exact: true });
  await expect(lasts).not.toHaveValue("");
  await lasts.fill("3–4 недели");
  await sheet.getByRole("button", { name: "Добавить услугу" }).click();
  await expect(sheet).toBeHidden();

  const [svc] = await (await request.get("/api/master/services", { headers })).json();
  expect(svc.details.lasts).toBe("3–4 недели");
  expect(svc.details.includes).toBeTruthy();

  await page.goto("/profile");
  await page.getByLabel("Опыт", { exact: true }).fill("6 лет");
  await page.getByRole("button", { name: "Сохранить" }).click();
  await expect.poll(async () => (await (await request.get("/api/master", { headers })).json()).about?.experience).toBe("6 лет");

  await page.goto(`/${slug}`);
  await expect(page.getByText("6 лет")).toBeVisible();
  await page.goto(`/${slug}?service=${svc.id}`);
  await expect(page.getByRole("heading", { name: "Сколько держится" })).toBeVisible();
  await expect(page.getByText("3–4 недели")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Для кого" })).toHaveCount(svc.details.for_whom ? 1 : 0);
});
