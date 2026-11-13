import { Link } from "@tanstack/react-router";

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

/** The paper panel shared by tables, lists and skeletons. */
export const surfaceClass = "panel overflow-hidden";

export function PageHeader({
  title,
  description,
  meta,
  actions,
  back,
  leading,
  badges,
}: {
  title: string;
  description?: string;
  meta?: React.ReactNode;
  actions?: React.ReactNode;
  back?: React.ReactNode;
  leading?: React.ReactNode;
  badges?: React.ReactNode;
}) {
  return (
    <div>
      {back}
      <div className="flex flex-wrap items-end justify-between gap-x-6 gap-y-3 pb-4">
        {leading ? <div className="shrink-0">{leading}</div> : null}
        <div className="min-w-0 flex-1 basis-full sm:basis-0">
          <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <h1 className="page-title text-4xl break-words sm:text-5xl">{title}</h1>
            {meta ? (
              <span className="bib text-muted-foreground border-border max-w-full truncate border font-mono text-[0.65rem] font-normal tracking-[0.08em]">
                {meta}
              </span>
            ) : null}
          </div>
          {description ? (
            <p className="text-muted-foreground mt-2 max-w-[64ch] text-sm break-words text-pretty">
              {description}
            </p>
          ) : null}
          {badges ? <div className="mt-3 flex flex-wrap items-center gap-2">{badges}</div> : null}
        </div>
        {actions ? (
          <div className="flex shrink-0 flex-wrap items-center justify-end gap-2 max-sm:ml-auto">
            {actions}
          </div>
        ) : null}
      </div>
      <div className="bg-foreground h-0.5 w-full" aria-hidden="true" />
    </div>
  );
}

type BackLinkProps = { children: React.ReactNode } & (
  | {
      to:
        | "/"
        | "/championships"
        | "/teams"
        | "/athletes"
        | "/seasons"
        | "/institutions"
        | "/users"
        | "/roles"
        | "/permissions"
        | "/disciplines"
        | "/neighborhoods"
        | "/settings";
      params?: never;
    }
  | { to: "/championships/$championshipId"; params: { championshipId: string } }
  | { to: "/teams/$teamId"; params: { teamId: string } }
  | { to: "/athletes/$athleteId"; params: { athleteId: string } }
  | { to: "/seasons/$seasonId"; params: { seasonId: string } }
  | { to: "/disciplines/$disciplineId"; params: { disciplineId: string } }
  | { to: "/neighborhoods/$neighborhoodId"; params: { neighborhoodId: string } }
  | { to: "/institutions/$institutionId"; params: { institutionId: string } }
  | { to: "/rulesets/$rulesetId"; params: { rulesetId: string } }
);

export function BackLink({ to, params, children }: BackLinkProps) {
  return (
    <Link
      to={to as "/"}
      params={params as never}
      className="text-muted-foreground hover:text-foreground mb-3 inline-flex items-center gap-1 text-xs font-semibold"
    >
      <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={2} className="size-3.5" />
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
    <div className="bg-background flex min-h-svh flex-col items-center justify-center gap-6 p-4">
      <Link to="/" className="page-title text-2xl tracking-[0.04em]">
        Sports
      </Link>
      <div className={`${surfaceClass} w-full max-w-sm p-6 text-center`}>
        <h1 className="page-title text-3xl">{title}</h1>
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
        <Skeleton className="h-10 w-64" />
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
      <div className="bg-muted/40 border-b" style={{ height: 32 }} />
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
          <Skeleton className="mt-0.5 size-4 shrink-0 rounded-[2px]" />
          <div className="min-w-0 flex-1 space-y-1.5">
            <Skeleton className="h-3 w-40 max-w-full" />
            <Skeleton className="h-3 w-64 max-w-full" />
          </div>
        </div>
      ))}
    </div>
  );
}
