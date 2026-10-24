import { expect, test } from "@playwright/test";

// Without a Telegram bot (local and CI) the sign-in explains itself instead of a dead button.
test("my bookings page without a bot", async ({ page }) => {
  await page.goto("/my");
  await expect(page.getByRole("heading", { name: /^(My bookings|Мои записи|Менин жазылууларым)$/ })).toBeVisible();
  await expect(page.getByText(/isn't available yet|пока не работает|азырынча иштебейт/)).toBeVisible();
  await expect(page.getByRole("link", { name: /Telegram/ })).toHaveCount(0);
});
