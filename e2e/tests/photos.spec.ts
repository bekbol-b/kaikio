import { deflateSync } from "node:zlib";
import { expect, test } from "@playwright/test";

// A solid-colour PNG, big enough for the API's minimum side.
function png(w: number, h: number, [r, g, b]: number[]): Buffer {
  const crcTable = Array.from({ length: 256 }, (_, n) => {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    return c >>> 0;
  });
  const crc = (buf: Buffer) => {
    let c = 0xffffffff;
    for (const byte of buf) c = crcTable[(c ^ byte) & 0xff] ^ (c >>> 8);
    return (c ^ 0xffffffff) >>> 0;
  };
  const chunk = (type: string, data: Buffer) => {
    const len = Buffer.alloc(4);
    len.writeUInt32BE(data.length);
    const body = Buffer.concat([Buffer.from(type), data]);
    const sum = Buffer.alloc(4);
    sum.writeUInt32BE(crc(body));
    return Buffer.concat([len, body, sum]);
  };
  const ihdr = Buffer.alloc(13);
  ihdr.writeUInt32BE(w, 0);
  ihdr.writeUInt32BE(h, 4);
  ihdr.set([8, 2, 0, 0, 0], 8);
  const row = Buffer.concat([Buffer.from([0]), Buffer.alloc(w * 3, Buffer.from([r, g, b]))]);
  const raw = Buffer.concat(Array.from({ length: h }, () => row));
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", ihdr),
    chunk("IDAT", deflateSync(raw)),
    chunk("IEND", Buffer.alloc(0)),
  ]);
}

// A master adds photos of their work, puts the second one first, and a client
// sees them on the booking page in that order.
test("master adds photos and clients see them", async ({ page, request }) => {
  const slug = `e2e-photo-${Date.now().toString(36)}`;
  const reg = await request.post("/api/register", {
    data: { email: `${slug}@example.com`, password: "nails-in-osh-2026" },
  });
  expect(reg.status()).toBe(201);
  const { token } = await reg.json();
  const headers = { Authorization: `Bearer ${token}` };
  expect((await request.put("/api/master", { headers, data: { slug, display_name: "Aiza E2E" } })).ok()).toBeTruthy();

  await page.goto("/login");
  await page.evaluate((t) => localStorage.setItem("kaikio_token", t), token);
  await page.goto("/photos");
  await page.locator('input[type="file"]').setInputFiles([
    { name: "red.png", mimeType: "image/png", buffer: png(400, 300, [200, 40, 40]) },
    { name: "blue.png", mimeType: "image/png", buffer: png(300, 400, [40, 40, 200]) },
  ]);
  await expect(page.getByText(/^(2 of 20|2 из 20|20 ичинен 2)$/)).toBeVisible();

  const before = await (await request.get("/api/master/photos", { headers })).json();
  expect(before).toHaveLength(2);
  // Portrait photo came second; make it the first one.
  expect(before[1].height).toBeGreaterThan(before[1].width);
  await page.locator("button img").nth(1).click();
  await page.getByRole("button", { name: /^(Make it first|Сделать первым|Биринчи кылуу)$/ }).click();
  await expect.poll(async () => (await (await request.get("/api/master/photos", { headers })).json())[0].id).toBe(before[1].id);

  await page.goto(`/${slug}`);
  const strip = page.getByRole("region", { name: /^(Work|Работы|Иштер)$/ });
  await expect(strip.getByRole("img")).toHaveCount(2);
  await expect(strip.getByRole("img").first()).toHaveAttribute("src", before[1].url);
  await strip.getByRole("button").first().click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toBeHidden();
});
