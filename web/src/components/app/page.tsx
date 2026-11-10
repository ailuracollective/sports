import { ApiError } from "@/lib/api/client";

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    const detail = error.errors
      .map((item) => item.detail ?? item.title)
      .filter(Boolean)
      .join(" ");
    return error.code ? `${detail} (${error.code})` : detail;
  }
  if (error instanceof Error) return error.message;
  return "Unexpected error";
}

export function isForbidden(error: unknown): boolean {
  return error instanceof ApiError && error.status === 403;
}

export function PageHeader({
  title,
  description,
  actions,
}: {
  title: string;
  description?: string;
  actions?: React.ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 className="text-xl font-semibold tracking-tight">{title}</h1>
        {description ? <p className="text-muted-foreground mt-1 text-sm">{description}</p> : null}
      </div>
      {actions ? <div className="flex items-center gap-2">{actions}</div> : null}
    </div>
  );
}

export function ErrorNotice({ error }: { error: unknown }) {
  return (
    <p className="border-destructive/40 bg-destructive/10 text-destructive rounded-2xl border px-3 py-2 text-sm">
      {errorMessage(error)}
    </p>
  );
}

export function Loading() {
  return <p className="text-muted-foreground text-sm">Loading…</p>;
}

export function EmptyState({ children }: { children: React.ReactNode }) {
  return <p className="text-muted-foreground py-6 text-sm">{children}</p>;
}
