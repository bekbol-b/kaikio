// Photos from a phone camera are 3–12 MB; the booking page needs far less.
// Shrinking happens in the browser so uploads are quick on mobile data.

const MAX_SIDE = 1600;
const QUALITY = 0.85;

/** A JPEG of `file` no larger than 1600px on the long side, turned upright. */
export async function shrinkPhoto(file: File): Promise<Blob> {
  // createImageBitmap applies the EXIF orientation, so portrait shots stay portrait.
  const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
  const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("canvas");
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close();
  return new Promise((resolve, reject) =>
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error("toBlob"))), "image/jpeg", QUALITY),
  );
}
