import { expect, test } from "@playwright/test";

// Smoke test: a master set up through the API shows up on their public
// booking page with their services and free time slots.
test("client opens a master's booking page", async ({ page, request }) => {
  const id = Date.now().toString(36);
  const slug = `e2e-${id}`;

  const reg = await request.post("/api/register", {
    data: { email: `${slug}@example.com`, password: "nails-in-osh-2026" },
  });
  expect(reg.status()).toBe(201);
  const { token } = await reg.json();
  const headers = { Authorization: `Bearer ${token}` };

  expect((await request.put("/api/master", { headers, data: { slug, display_name: "Aiza E2E" } })).ok()).toBeTruthy();
  expect(
    (await request.post("/api/master/services", { headers, data: { name: "Manicure E2E", price: 800, duration_min: 60 } })).ok(),
  ).toBeTruthy();

  await page.goto(`/${slug}`);
  await expect(page.getByRole("heading", { name: "Aiza E2E" })).toBeVisible();
  await page.getByText("Manicure E2E").click();
  // The service opens full screen; time is the next step.
  await page.getByRole("button", { name: /Choose a time|Выбрать время|Убакыт тандоо/ }).click();
  // After picking a service the page offers start times like "10:00".
  await expect(page.getByText(/^\d{2}:\d{2}$/).first()).toBeVisible();
});
