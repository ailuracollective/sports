import { Link } from "@tanstack/react-router";
import { HugeiconsIcon } from "@hugeicons/react";
import {
  Analytics01Icon,
  DashboardSquare01Icon,
  File01Icon,
  Folder01Icon,
  Key01Icon,
  LockIcon,
  Settings05Icon,
  UserGroupIcon,
} from "@hugeicons/core-free-icons";

import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarRail,
} from "@/components/shadcn/sidebar";
import { useMe } from "@/lib/api/queries";
import { NavMain, type NavItem } from "./nav-main";
import { NavUser } from "./nav-user";

const items: NavItem[] = [
  {
    title: "Overview",
    to: "/",
    icon: <HugeiconsIcon icon={DashboardSquare01Icon} strokeWidth={2} />,
  },
  {
    title: "Accounts",
    to: "/users",
    icon: <HugeiconsIcon icon={UserGroupIcon} strokeWidth={2} />,
  },
  {
    title: "Roles",
    to: "/roles",
    icon: <HugeiconsIcon icon={LockIcon} strokeWidth={2} />,
  },
  {
    title: "Permissions",
    to: "/permissions",
    icon: <HugeiconsIcon icon={Key01Icon} strokeWidth={2} />,
  },
  {
    title: "Disciplines",
    to: "/disciplines",
    icon: <HugeiconsIcon icon={Folder01Icon} strokeWidth={2} />,
  },
  {
    title: "Capabilities",
    to: "/capabilities",
    icon: <HugeiconsIcon icon={Analytics01Icon} strokeWidth={2} />,
  },
  {
    title: "New ruleset",
    to: "/rulesets/new",
    icon: <HugeiconsIcon icon={File01Icon} strokeWidth={2} />,
  },
  {
    title: "Account",
    to: "/account",
    icon: <HugeiconsIcon icon={Settings05Icon} strokeWidth={2} />,
  },
];

export function AppSidebar(props: React.ComponentProps<typeof Sidebar>) {
  const { data: me } = useMe();
  const user = {
    name: me?.data.attributes.name ?? "Account",
    email: me?.data.attributes.email ?? "",
  };

  return (
    <Sidebar collapsible="offcanvas" {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              className="data-[slot=sidebar-menu-button]:p-1.5!"
              render={<Link to="/" />}
            >
              <span className="text-base font-semibold">Sports</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        <NavMain items={items} />
      </SidebarContent>
      <SidebarFooter>
        <NavUser user={user} />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}
