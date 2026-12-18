import { expect, test } from "@playwright/test";

// A master writes a service in Russian and adds an English translation in the
// editor; a client who picks EN sees it, one who picks KY sees the main text.
test("clients see the master's texts in their language", async ({ page, request }) => {
  const slug = `e2e-tr-${Date.now().toString(36)}`;
  const reg = await request.post("/api/register", {
    data: { email: `${slug}@example.com`, password: "nails-in-osh-2026" },
  });
  expect(reg.status()).toBe(201);
  const { token } = await reg.json();
  const headers = { Authorization: `Bearer ${token}` };
  const profile = { slug, display_name: "Aiza E2E", bio: "Мастер маникюра", locale: "ru" };
  expect((await request.put("/api/master", { headers, data: profile })).ok()).toBeTruthy();
  const svc = await (
    await request.post("/api/master/services", {
      headers,
      data: { name: "Маникюр", description: "С покрытием", price: 800, duration_min: 60 },
    })
  ).json();

  await page.goto("/login");
  await page.evaluate((t) => {
    localStorage.setItem("kaikio_token", t);
    localStorage.setItem("kaikio_lang", "ru");
  }, token);
  await page.goto("/services");
  await page.getByRole("button", { name: /Маникюр/ }).click();
  const sheet = page.getByRole("dialog");
  await sheet.getByRole("group", { name: "Язык текста" }).getByRole("button", { name: "EN" }).click();
  await expect(sheet.getByLabel("Цена, сом")).toBeHidden();
  await sheet.getByRole("textbox", { name: "Название", exact: true }).fill("Manicure");
  await sheet.getByRole("textbox", { name: "Описание", exact: true }).fill("With gel polish");
  await sheet.getByRole("button", { name: "Сохранить" }).click();
  await expect(sheet).toBeHidden();

  await page.goto("/profile");
  await page.getByRole("group", { name: "Язык текста" }).getByRole("button", { name: "EN" }).click();
  await page.getByRole("textbox", { name: "О себе", exact: true }).fill("Nail artist");
  await page.getByRole("button", { name: "Сохранить" }).click();
  await expect
    .poll(async () => (await (await request.get("/api/master", { headers })).json()).translations?.en?.bio)
    .toBe("Nail artist");

  await page.evaluate(() => localStorage.setItem("kaikio_lang", "en"));
  await page.goto(`/${slug}`);
  await expect(page.getByText("Nail artist")).toBeVisible();
  await page.goto(`/${slug}?service=${svc.id}`);
  await expect(page.getByRole("heading", { name: "Manicure" })).toBeVisible();
  await expect(page.getByText("With gel polish")).toBeVisible();

  await page.evaluate(() => localStorage.setItem("kaikio_lang", "ky"));
  await page.reload();
  await expect(page.getByRole("heading", { name: "Маникюр" })).toBeVisible();
  await expect(page.getByText("С покрытием")).toBeVisible();
});
