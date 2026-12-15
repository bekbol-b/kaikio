import QRCode from "qrcode";

// The master's QR code, drawn module by module so it looks like part of the
// brand: joined rounded modules, rounded finder eyes and the app icon in a clean hole
// in the middle. Level H survives the covered centre (up to ~30% can be lost;
// the hole takes about 7%).

const INK = "#151515";
const PAPER = "#ffffff";

// The app icon (public/icon.svg): yellow square, ink cuckoo, white beak and wing.
const ICON_SVG =
  '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 120 120"><rect width="120" height="120" rx="26" fill="#FFE14D"/>' +
  '<g transform="translate(3.24 11.41) scale(0.86)"><path d="M50 27 Q49 11 64 7 Q61 19 60 26 Z" fill="#151515"/>' +
  '<circle cx="56" cy="64" r="40" fill="#151515"/>' +
  '<path d="M91 46 L114 54 L91 62 Z" fill="#fff" stroke="#fff" stroke-width="2.5" stroke-linejoin="round"/>' +
  '<circle cx="75" cy="47" r="8.5" fill="#fff"/><circle cx="77.8" cy="46.5" r="4.3" fill="#151515"/>' +
  '<path d="M56 64 L49.01 90.08 A27 27 0 0 1 29.92 57.01 Z" fill="#fff"/></g></svg>';

export async function brandedQR(text: string, size = 1024): Promise<string> {
  const qr = QRCode.create(text, { errorCorrectionLevel: "H" });
  const n = qr.modules.size;
  const dark = (r: number, c: number) => qr.modules.get(r, c) === 1;

  const quiet = 3; // modules of white around the code
  const m = size / (n + 2 * quiet);
  const canvas = document.createElement("canvas");
  canvas.width = canvas.height = size;
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("no canvas");
  ctx.fillStyle = PAPER;
  ctx.fillRect(0, 0, size, size);

  // The centre hole: whole modules only, an odd count so it sits exactly in the middle.
  let hole = Math.round(n * 0.27);
  if (hole % 2 === 0) hole += 1;
  const h0 = (n - hole) / 2;
  const inHole = (r: number, c: number) => r >= h0 && r < h0 + hole && c >= h0 && c < h0 + hole;
  const inEye = (r: number, c: number) => (r < 7 && c < 7) || (r < 7 && c >= n - 7) || (r >= n - 7 && c < 7);
  const at = (i: number) => (quiet + i) * m;

  // Data modules join into smooth shapes: a corner is rounded only where
  // neither neighbour on that side is dark, so runs stay solid for scanners.
  ctx.fillStyle = INK;
  const on = (r: number, c: number) =>
    r >= 0 && c >= 0 && r < n && c < n && dark(r, c) && !inEye(r, c) && !inHole(r, c);
  const k = m * 0.42;
  ctx.beginPath();
  for (let r = 0; r < n; r++) {
    for (let c = 0; c < n; c++) {
      if (!on(r, c)) continue;
      const up = on(r - 1, c);
      const down = on(r + 1, c);
      const left = on(r, c - 1);
      const right = on(r, c + 1);
      ctx.roundRect(at(c), at(r), m, m, [
        up || left ? 0 : k,
        up || right ? 0 : k,
        down || right ? 0 : k,
        down || left ? 0 : k,
      ]);
    }
  }
  ctx.fill();

  // Finder eyes: a rounded ring and a rounded pupil.
  for (const [r, c] of [
    [0, 0],
    [0, n - 7],
    [n - 7, 0],
  ]) {
    const x = at(c);
    const y = at(r);
    ctx.beginPath();
    ctx.roundRect(x, y, 7 * m, 7 * m, 2.2 * m);
    ctx.roundRect(x + m, y + m, 5 * m, 5 * m, 1.4 * m);
    ctx.fill("evenodd");
    ctx.beginPath();
    ctx.roundRect(x + 2 * m, y + 2 * m, 3 * m, 3 * m, 0.9 * m);
    ctx.fill();
  }

  // The app icon fills the hole with one module of white around it.
  const img = new Image();
  img.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(ICON_SVG);
  await img.decode();
  const icon = (hole - 2) * m;
  ctx.drawImage(img, at(h0 + 1), at(h0 + 1), icon, icon);

  return canvas.toDataURL("image/png");
}
