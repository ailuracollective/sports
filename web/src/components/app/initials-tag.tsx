function initials(name: string) {
  const parts = name.trim().split(/\s+/).slice(0, 2);
  return parts.map((part) => part[0]?.toUpperCase() ?? "").join("") || "?";
}

/** A person's initials in the same square tag language as the rest of the record. */
export function InitialsTag({ name, className = "" }: { name: string; className?: string }) {
  return (
    <span
      aria-hidden="true"
      className={`border-border bg-muted/40 text-foreground grid size-8 shrink-0 place-items-center border font-mono text-[10px] font-semibold tracking-[0.02em] ${className}`}
    >
      {initials(name)}
    </span>
  );
}
