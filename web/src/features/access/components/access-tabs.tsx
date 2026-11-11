import { Link } from "@tanstack/react-router";

const tabs = [
  { to: "/users", label: "Cuentas", value: "users" },
  { to: "/roles", label: "Roles", value: "roles" },
  { to: "/permissions", label: "Permisos", value: "permissions" },
] as const;

/** Accounts, roles and permissions are one system-access section; each tab keeps its URL. */
export function AccessTabs({ active }: { active: "users" | "roles" | "permissions" }) {
  return (
    <div className="bg-muted inline-flex items-center gap-1 rounded-full p-1" role="tablist">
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
                ? "bg-card text-foreground ring-border rounded-full px-3.5 py-1.5 text-sm font-medium ring-1"
                : "text-muted-foreground hover:text-foreground rounded-full px-3.5 py-1.5 text-sm transition-colors"
            }
          >
            {tab.label}
          </Link>
        );
      })}
    </div>
  );
}
