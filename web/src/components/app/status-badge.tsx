import { Badge } from "@/components/shadcn/badge";
import { cn } from "@/lib/utils";

/** Active/inactive state badge with a semantic color and a leading dot. */
export function StatusBadge({
  active,
  activeLabel = "Activo",
  inactiveLabel = "Inactivo",
  className,
}: {
  active: boolean;
  activeLabel?: string;
  inactiveLabel?: string;
  className?: string;
}) {
  return (
    <Badge
      variant={active ? "default" : "outline"}
      className={cn(
        "rounded-[1px] border font-mono text-[9px] font-medium tracking-[0.06em] uppercase",
        active
          ? "border-success/35 bg-success/10 text-success"
          : "text-muted-foreground border-border bg-muted/30",
        className,
      )}
    >
      <span
        aria-hidden="true"
        className={cn("size-1.5 rounded-full", active ? "bg-success" : "bg-muted-foreground/50")}
      />
      {active ? activeLabel : inactiveLabel}
    </Badge>
  );
}
