import { HugeiconsIcon } from "@hugeicons/react";
import { RefreshIcon } from "@hugeicons/core-free-icons";

import { ErrorNotice, PageHeader, surfaceClass } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { Skeleton } from "@/components/shadcn/skeleton";
import { apiBaseUrl } from "@/lib/api/client";
import { useHealth } from "../queries";

const serviceLabels: Record<string, string> = {
  database: "Base de datos",
  cache: "Caché",
  mail: "Correo",
  disk: "Almacenamiento",
  logs: "Registros",
};

const serviceStatus: Record<string, string> = {
  up: "Disponible",
  down: "No disponible",
  disabled: "No configurado",
  configured: "Configurado",
};

const overallStatus: Record<string, string> = {
  ok: "Disponible",
  degraded: "Degradado",
  down: "No disponible",
};

function serviceTone(status: string) {
  if (status === "down") return "bg-destructive";
  if (status === "up" || status === "configured") return "bg-success";
  return "bg-muted-foreground/40";
}

function overallTone(status: string | undefined) {
  if (status === "down") return "bg-destructive";
  if (status === "degraded") return "bg-warning";
  return "bg-success";
}

export function ApiPage() {
  const health = useHealth();
  const attributes = health.data?.data.attributes;
  const status = attributes?.status;
  const overall = status ? (overallStatus[status] ?? status) : "Comprobando";

  return (
    <div className="space-y-6">
      <PageHeader
        title="API"
        description="La API que sirve este panel y que leen los sistemas de la federación."
        actions={
          <Button variant="outline" onClick={() => health.refetch()} disabled={health.isPending}>
            <HugeiconsIcon icon={RefreshIcon} strokeWidth={2} />
            Comprobar de nuevo
          </Button>
        }
      />

      <section className={`${surfaceClass} p-5`}>
        <dl className="grid gap-4 text-sm sm:grid-cols-[10rem_1fr]">
          <dt className="text-muted-foreground">Estado</dt>
          <dd className="flex items-center gap-2 font-medium" aria-live="polite">
            {health.isPending ? (
              <Skeleton className="h-4 w-28 max-w-full" />
            ) : (
              <>
                <span aria-hidden="true" className={`size-2 rounded-full ${overallTone(status)}`} />
                {overall}
              </>
            )}
          </dd>

          {health.isPending ? (
            <>
              <dt className="text-muted-foreground">
                <Skeleton className="h-4 w-24" />
              </dt>
              <dd>
                <Skeleton className="h-4 w-28" />
              </dd>
              <dt className="text-muted-foreground">
                <Skeleton className="h-4 w-16" />
              </dt>
              <dd>
                <Skeleton className="h-4 w-24" />
              </dd>
            </>
          ) : (
            attributes?.services.map((service) => (
              <div key={service.name} className="contents">
                <dt className="text-muted-foreground">
                  {serviceLabels[service.name] ?? service.name}
                </dt>
                <dd className="flex items-center gap-2">
                  <span
                    aria-hidden="true"
                    className={`size-2 rounded-full ${serviceTone(service.status)}`}
                  />
                  {serviceStatus[service.status] ?? service.status}
                </dd>
              </div>
            ))
          )}

          <dt className="text-muted-foreground">Dirección</dt>
          <dd className="font-mono text-xs break-all">{apiBaseUrl}</dd>

          <dt className="text-muted-foreground">Referencia</dt>
          <dd>
            <a
              href={`${apiBaseUrl}/api/docs`}
              target="_blank"
              rel="noreferrer"
              className="break-all underline underline-offset-4"
            >
              {apiBaseUrl}/api/docs
            </a>
          </dd>
        </dl>
      </section>

      {health.error ? <ErrorNotice error={health.error} onRetry={() => health.refetch()} /> : null}
    </div>
  );
}
