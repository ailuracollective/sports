import { useEffect, useState } from "react";

/**
 * A record image (athlete photo or team crest) with a fallback. The image source
 * is a short-lived signed URL; the API never proxies the bytes. `aspect`
 * controls the frame: square for crests, portrait for ID photos.
 */
export function RecordImage({
  src,
  alt,
  fallback,
  size = 40,
  aspect = "square",
  fit = "cover",
  className = "",
}: {
  src?: string;
  alt: string;
  fallback: React.ReactNode;
  size?: number;
  aspect?: "square" | "portrait";
  fit?: "cover" | "contain";
  className?: string;
}) {
  const [failed, setFailed] = useState(false);

  useEffect(() => setFailed(false), [src]);

  const height = aspect === "portrait" ? Math.round((size * 4) / 3) : size;

  if (!src || failed) {
    return (
      <span
        aria-hidden="true"
        className={`border-border bg-muted/40 text-muted-foreground grid shrink-0 place-items-center border ${className}`}
        style={{ width: size, height }}
      >
        {fallback}
      </span>
    );
  }

  return (
    <img
      src={src}
      alt={alt}
      width={size}
      height={height}
      loading="lazy"
      onError={() => setFailed(true)}
      className={`border-border bg-muted/40 shrink-0 border ${fit === "contain" ? "object-contain" : "object-cover"} ${className}`}
      style={{ width: size, height }}
    />
  );
}
