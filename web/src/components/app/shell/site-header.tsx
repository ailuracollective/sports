import { useRouterState } from "@tanstack/react-router";

import { Separator } from "@/components/shadcn/separator";
import { SidebarTrigger } from "@/components/shadcn/sidebar";

const titles: Array<[prefix: string, title: string]> = [
  ["/users", "Accounts"],
  ["/roles", "Roles"],
  ["/permissions", "Permissions"],
  ["/disciplines", "Disciplines"],
  ["/modalities", "Modalities"],
  ["/capabilities", "Capabilities"],
  ["/rulesets", "Rulesets"],
  ["/account", "Account"],
  ["/", "Overview"],
];

export function SiteHeader() {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const title = titles.find(([prefix]) => pathname.startsWith(prefix))?.[1] ?? "Sports";

  return (
    <header className="flex h-14 shrink-0 items-center gap-2 border-b">
      <div className="flex w-full items-center gap-1 px-4 lg:gap-2 lg:px-6">
        <SidebarTrigger className="-ml-1" />
        <Separator orientation="vertical" className="mx-2 h-4 data-vertical:self-auto" />
        <h1 className="text-base font-medium">{title}</h1>
      </div>
    </header>
  );
}
