import { Link } from "@tanstack/react-router";

const tabs = [
  { to: "/users", label: "Cuentas", value: "users" },
  { to: "/roles", label: "Roles", value: "roles" },
  { to: "/permissions", label: "Permisos", value: "permissions" },
] as const;

/** Accounts, roles and permissions are one system-access section; each tab keeps its URL. */
export function AccessTabs({ active }: { active: "users" | "roles" | "permissions" }) {
  return (
    <div className="border-border flex gap-1 border-b" role="tablist">
      {tabs.map((tab) => {
        const current = tab.value === active;
        return (
          <Link
            key={tab.value}
            to={tab.to}
            role="tab"
            aria-selected={current}
            className={
              current
                ? "border-foreground text-foreground -mb-px border-b-2 px-3 py-2 text-xs font-semibold"
                : "text-muted-foreground hover:text-foreground px-3 py-2 text-xs font-medium transition-colors"
            }
          >
            {tab.label}
          </Link>
        );
      })}
    </div>
  );
}
