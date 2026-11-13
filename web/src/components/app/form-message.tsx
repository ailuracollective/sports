import { HugeiconsIcon } from "@hugeicons/react";
import { InformationCircleIcon } from "@hugeicons/core-free-icons";

/** Context a form needs to avoid a wrong decision, not a validation error. */
export function FormMessage({ children }: { children: React.ReactNode }) {
  return (
    <div className="border-border bg-muted/40 text-muted-foreground flex gap-2 border p-2.5 text-[11.5px]">
      <HugeiconsIcon
        icon={InformationCircleIcon}
        strokeWidth={2}
        className="mt-px size-3.5 shrink-0"
      />
      <div className="text-pretty">{children}</div>
    </div>
  );
}
