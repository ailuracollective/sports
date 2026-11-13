export type NormalizeFit = "cover" | "contain";
export type NormalizeAspect = "square" | "portrait";

const SIZE = 512;
const QUALITY = 0.82;

/**
 * Normalizes a user image before the signed upload. `cover` crops to the target
 * aspect ratio; `contain` fits the whole image with transparent padding. The
 * portrait aspect is 3:4 (ID photo); the square is 1:1 (team crest). Canvas
 * also drops EXIF metadata, including GPS.
 */
export async function normalizeImage(
  file: File,
  options: { size?: number; aspect?: NormalizeAspect; fit?: NormalizeFit } = {},
): Promise<File> {
  const size = options.size ?? SIZE;
  const aspect = options.aspect ?? "square";
  const fit = options.fit ?? "cover";
  const targetWidth = aspect === "portrait" ? 384 : size;
  const targetHeight = size;
  const source = URL.createObjectURL(file);
  try {
    const image = new Image();
    image.src = source;
    await image.decode();

    const canvas = document.createElement("canvas");
    canvas.width = targetWidth;
    canvas.height = targetHeight;
    const context = canvas.getContext("2d");
    if (!context) throw new Error("No se pudo preparar la imagen.");

    context.imageSmoothingEnabled = true;
    context.imageSmoothingQuality = "high";

    if (fit === "cover") {
      const targetRatio = targetWidth / targetHeight;
      const imageRatio = image.naturalWidth / image.naturalHeight;
      let sx = 0;
      let sy = 0;
      let sw = image.naturalWidth;
      let sh = image.naturalHeight;
      if (imageRatio > targetRatio) {
        sh = image.naturalHeight;
        sw = Math.round(sh * targetRatio);
        sx = (image.naturalWidth - sw) / 2;
      } else {
        sw = image.naturalWidth;
        sh = Math.round(sw / targetRatio);
        sy = (image.naturalHeight - sh) / 2;
      }
      context.drawImage(image, sx, sy, sw, sh, 0, 0, targetWidth, targetHeight);
    } else {
      const scale = Math.min(targetWidth / image.naturalWidth, targetHeight / image.naturalHeight);
      const width = Math.round(image.naturalWidth * scale);
      const height = Math.round(image.naturalHeight * scale);
      context.drawImage(
        image,
        Math.round((targetWidth - width) / 2),
        Math.round((targetHeight - height) / 2),
        width,
        height,
      );
    }

    const webp = await encode(canvas, "image/webp", QUALITY);
    const blob =
      webp ?? (await encode(canvas, fit === "contain" ? "image/png" : "image/jpeg", 0.85));
    if (!blob) throw new Error("No se pudo codificar la imagen.");

    const extension =
      blob.type === "image/webp" ? "webp" : blob.type === "image/png" ? "png" : "jpg";
    const base = file.name.replace(/\.[^.]+$/, "") || "imagen";
    return new File([blob], `${base}.${extension}`, { type: blob.type });
  } finally {
    URL.revokeObjectURL(source);
  }
}

function encode(canvas: HTMLCanvasElement, type: string, quality: number): Promise<Blob | null> {
  return new Promise((resolve) => canvas.toBlob(resolve, type, quality));
}
