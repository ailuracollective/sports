import { HugeiconsIcon } from "@hugeicons/react";
import { Moon02Icon, Sun03Icon } from "@hugeicons/core-free-icons";

import { Button } from "@/components/shadcn/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/shadcn/tooltip";
import { setTheme, useTheme } from "@/lib/theme";

export function ThemeToggle() {
  const dark = useTheme() === "dark";
  const label = dark ? "Modo claro" : "Modo oscuro";

  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <Button
            variant="ghost"
            aria-label={label}
            className="size-11 md:size-8"
            onClick={() => setTheme(dark ? "light" : "dark")}
          >
            <HugeiconsIcon icon={dark ? Sun03Icon : Moon02Icon} strokeWidth={2} />
          </Button>
        }
      />
      <TooltipContent side="bottom">{label}</TooltipContent>
    </Tooltip>
  );
}
