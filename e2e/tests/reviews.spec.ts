import { expect, test } from "@playwright/test";

// A client rates yesterday's visit from their booking link; the master hides
// the text, and the master's page still shows the stars and the reason.
test("client reviews a visit and the master hides the text", async ({ page, request }) => {
  const slug = `e2e-rev-${Date.now().toString(36)}`;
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
  const yesterday = new Intl.DateTimeFormat("en-CA", { timeZone: "Asia/Bishkek" }).format(new Date(Date.now() - 86_400_000));
  const res = await request.post("/api/master/bookings", {
    headers,
    data: { service_id: svc.id, starts_at: `${yesterday}T12:00`, client_name: "Bermet Kasymova", client_phone: "+996555123456" },
  });
  expect(res.status()).toBe(201);
  const booking = await res.json();

  await page.goto(`/b/${booking.client_token}`);
  await expect(page.getByRole("heading", { name: /How did it go\?|Как всё прошло\?|Баары кандай өттү\?/ })).toBeVisible();
  await page.getByRole("radio").nth(4).click();
  await page.getByRole("textbox", { name: /^(Review text|Текст отзыва|Пикирдин тексти)$/ }).fill("Very neat work, thank you!");
  await page.getByRole("button", { name: /^(Send review|Отправить отзыв|Пикир жөнөтүү)$/ }).click();
  await expect(
    page.getByRole("heading", { name: /Thanks for your review|Спасибо за отзыв|Пикириңиз үчүн рахмат/ }),
  ).toBeVisible();

  await page.goto(`/${slug}`);
  const reviews = page.locator("#reviews");
  await expect(reviews.getByText("Very neat work, thank you!")).toBeVisible();
  await expect(reviews.getByText("Bermet K.", { exact: false })).toBeVisible();

  await page.goto("/login");
  await page.evaluate((t) => localStorage.setItem("kaikio_token", t), token);
  await page.goto("/reviews");
  await page.getByRole("button", { name: /^(Hide text|Скрыть текст|Текстти жашыруу)$/ }).click();
  await page.getByRole("button", { name: /^(Personal details|Личные данные|Жеке маалымат)$/i }).click();
  await expect(page.getByRole("button", { name: /^(Show text|Показать текст|Текстти көрсөтүү)$/ })).toBeVisible();

  await page.goto(`/${slug}`);
  await expect(reviews.getByText("Very neat work, thank you!")).toHaveCount(0);
  await expect(reviews.getByText(/personal details|личные данные|жеке маалымат/)).toBeVisible();
  // The hidden review keeps its stars; one review is too few for an average.
  await expect(reviews.getByRole("img", { name: /5 out of 5|5 из 5|5тен 5/ })).toHaveCount(1);
});
