import { Link } from "@tanstack/react-router";

import { Backdrop } from "@/components/app/backdrop";
import { HugeiconsIcon } from "@hugeicons/react";
import { AlertCircleIcon, ArrowLeft01Icon, RefreshIcon } from "@hugeicons/core-free-icons";

import { ApiError } from "@/lib/api/client";
import { Alert, AlertAction, AlertDescription, AlertTitle } from "@/components/shadcn/alert";
import { Button } from "@/components/shadcn/button";
import { Skeleton } from "@/components/shadcn/skeleton";

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    const detail = error.errors
      .map((item) => item.detail ?? item.title)
      .filter(Boolean)
      .join(" ");
    return error.code ? `${detail} (${error.code})` : detail;
  }
  if (error instanceof Error) return error.message;
  return "Error inesperado";
}

export function isForbidden(error: unknown): boolean {
  return error instanceof ApiError && error.status === 403;
}

/** The raised panel shared by tables, lists and skeletons: shadcn's Card surface. */
export const surfaceClass = "glass-panel overflow-hidden rounded-[20px]";

export function PageHeader({
  title,
  description,
  meta,
  actions,
  back,
}: {
  title: string;
  description?: string;
  meta?: React.ReactNode;
  actions?: React.ReactNode;
  back?: React.ReactNode;
}) {
  return (
    <div className="space-y-4">
      {back}

      <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3">
        <div className="min-w-0 flex-1 basis-full space-y-1 sm:basis-0">
          <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <h1 className="min-w-0 max-w-full text-2xl font-semibold tracking-tight break-words sm:truncate sm:text-3xl">
              {title}
            </h1>
            {meta ? (
              <div className="text-muted-foreground min-w-0 max-w-full truncate font-mono text-xs">
                {meta}
              </div>
            ) : null}
          </div>
          {description ? (
            <p className="text-muted-foreground max-w-[65ch] text-sm break-words text-pretty">
              {description}
            </p>
          ) : null}
        </div>
        {actions ? (
          <div className="flex shrink-0 flex-wrap items-center justify-end gap-2 max-sm:ml-auto">
            {actions}
          </div>
        ) : null}
      </div>
    </div>
  );
}

type BackLinkProps = { children: React.ReactNode } & (
  | {
      to:
        | "/"
        | "/users"
        | "/roles"
        | "/permissions"
        | "/disciplines"
        | "/neighborhoods"
        | "/institutions"
        | "/athletes"
        | "/settings";
      params?: never;
    }
  | { to: "/disciplines/$disciplineId"; params: { disciplineId: string } }
  | { to: "/neighborhoods/$neighborhoodId"; params: { neighborhoodId: string } }
  | { to: "/institutions/$institutionId"; params: { institutionId: string } }
  | { to: "/athletes/$athleteId"; params: { athleteId: string } }
  | { to: "/rulesets/$rulesetId"; params: { rulesetId: string } }
);

export function BackLink({ to, params, children }: BackLinkProps) {
  return (
    // The union of route paths is narrower than Link's generic props.
    <Link
      to={to as "/"}
      params={params as never}
      className="text-muted-foreground hover:text-foreground inline-flex items-center gap-1 text-sm"
    >
      <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={2} className="size-4" />
      {children}
    </Link>
  );
}

export function ErrorNotice({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  return (
    <Alert variant="destructive">
      <HugeiconsIcon icon={AlertCircleIcon} strokeWidth={2} />
      <AlertTitle>{isForbidden(error) ? "No tienes acceso" : "Algo ha fallado"}</AlertTitle>
      <AlertDescription>{errorMessage(error)}</AlertDescription>
      {onRetry && !isForbidden(error) ? (
        <AlertAction>
          <Button variant="outline" size="sm" onClick={onRetry}>
            <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} />
            Reintentar
          </Button>
        </AlertAction>
      ) : null}
    </Alert>
  );
}

/** Full-screen states that render outside the app shell: 404 and route errors. */
function SystemScreen({
  title,
  description,
  children,
}: {
  title: string;
  description: string;
  children?: React.ReactNode;
}) {
  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-6 p-4">
      <Backdrop />
      <Link to="/" className="text-base font-semibold tracking-tight">
        Sports
      </Link>
      <div className={`${surfaceClass} w-full max-w-sm p-6 text-center`}>
        <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
        <p className="text-muted-foreground mt-2 text-sm text-pretty">{description}</p>
        {children ? (
          <div className="mt-6 flex flex-wrap items-center justify-center gap-2">{children}</div>
        ) : null}
      </div>
    </div>
  );
}

export function NotFoundPage() {
  return (
    <SystemScreen
      title="Esta página no existe"
      description="El enlace puede estar mal escrito o el registro ya no está disponible."
    >
      <Button render={<Link to="/" />}>Volver al resumen</Button>
    </SystemScreen>
  );
}

export function RouteError({ error, reset }: { error: unknown; reset: () => void }) {
  return (
    <SystemScreen
      title={isForbidden(error) ? "No tienes acceso" : "Algo ha fallado"}
      description={errorMessage(error)}
    >
      <Button variant="outline" onClick={reset}>
        <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} />
        Reintentar
      </Button>
      <Button render={<Link to="/" />}>Volver al resumen</Button>
    </SystemScreen>
  );
}

export function PageSkeleton() {
  return (
    <div className="space-y-6" aria-busy="true" aria-live="polite">
      <span className="sr-only">Cargando</span>
      <div className="space-y-2">
        <Skeleton className="h-8 w-52" />
        <Skeleton className="h-4 w-full max-w-80" />
      </div>
      <Skeleton className="h-64 w-full" />
    </div>
  );
}

export function TableSkeleton({ rows = 5 }: { rows?: number }) {
  return (
    <div className={surfaceClass} aria-busy="true">
      <span className="sr-only">Cargando</span>
      <div className="bg-muted/40 h-10 border-b" />
      {Array.from({ length: rows }, (_, index) => (
        <div
          key={index}
          className="flex items-center gap-3 border-b px-4 py-3.5 last:border-0 sm:gap-6"
        >
          <Skeleton className="h-4 w-24 sm:w-32" />
          <Skeleton className="h-4 w-32 sm:w-48" />
          <Skeleton className="ml-auto h-4 w-10 sm:w-16" />
        </div>
      ))}
    </div>
  );
}

/** Skeleton rows for a divided checklist or catalog panel. */
export function ListSkeleton({ rows = 4 }: { rows?: number }) {
  return (
    <div className={surfaceClass} aria-busy="true">
      <span className="sr-only">Cargando</span>
      {Array.from({ length: rows }, (_, index) => (
        <div key={index} className="flex items-start gap-3 border-b px-4 py-3 last:border-0">
          <Skeleton className="mt-0.5 size-4 shrink-0 rounded-md" />
          <div className="min-w-0 flex-1 space-y-1.5">
            <Skeleton className="h-3 w-40 max-w-full" />
            <Skeleton className="h-3 w-64 max-w-full" />
          </div>
        </div>
      ))}
    </div>
  );
}
