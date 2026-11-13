import { useEffect, useState } from "react";

/**
 * A square record image (athlete photo or team crest) with a fallback. The image
 * source is a short-lived signed URL; the API never proxies the bytes.
 */
export function RecordImage({
  src,
  alt,
  fallback,
  size = 40,
  className = "",
}: {
  src?: string;
  alt: string;
  fallback: React.ReactNode;
  size?: number;
  className?: string;
}) {
  const [failed, setFailed] = useState(false);

  useEffect(() => setFailed(false), [src]);

  if (!src || failed) {
    return (
      <span
        aria-hidden="true"
        className={`border-border bg-muted/40 text-muted-foreground grid shrink-0 place-items-center border ${className}`}
        style={{ width: size, height: size }}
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
      height={size}
      loading="lazy"
      onError={() => setFailed(true)}
      className={`border-border bg-muted/40 shrink-0 border object-cover ${className}`}
      style={{ width: size, height: size }}
    />
  );
}
