import { zodResolver } from "@hookform/resolvers/zod";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useParams } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { ConfirmDialog } from "@/components/app/confirm-dialog";
import { DataTable } from "@/components/app/data-table";
import { FormField } from "@/components/app/form-field";
import { Hint } from "@/components/app/hint";
import { NamedResourceSheet, type NamedResourceInput } from "@/components/app/named-resource-sheet";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import {
  BackLink,
  ErrorNotice,
  PageHeader,
  PageSkeleton,
  TableSkeleton,
} from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/shadcn/dialog";
import { Input } from "@/components/shadcn/input";
import { Spinner } from "@/components/shadcn/spinner";
import { Textarea } from "@/components/shadcn/textarea";
import { lastPage, totalOf } from "@/lib/api/list";
import { disciplines, type ModalityAttributes } from "../api";
import { disciplineKeys } from "../queries";

const modalitySchema = z.object({
  code: z
    .string()
    .min(2, "Mínimo 2 caracteres")
    .max(64)
    .regex(/^[a-z][a-z0-9_-]*$/, "Minúsculas, dígitos, _ o -"),
  name: z.string().min(1, "Introduce un nombre").max(120),
  description: z.string().max(255).optional(),
});

type ModalityInput = z.infer<typeof modalitySchema>;

export function DisciplineDetailPage() {
  const { disciplineId } = useParams({ from: "/_app/disciplines/$disciplineId" });
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [deactivating, setDeactivating] = useState(false);
  const [creatingModality, setCreatingModality] = useState(false);
  const modalityState = useListSearch({ sort: "name", filterFields: { code: "code" } });

  const discipline = useQuery({
    queryKey: disciplineKeys.detail(disciplineId),
    queryFn: () => disciplines.get(disciplineId),
  });
  const modalities = useQuery({
    queryKey: disciplineKeys.modalityList(disciplineId, modalityState.query),
    queryFn: () => disciplines.modalities(disciplineId, modalityState.query),
    placeholderData: keepPreviousData,
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => disciplines.update(disciplineId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: disciplineKeys.detail(disciplineId),
      });
      await queryClient.invalidateQueries({ queryKey: disciplineKeys.all });
      setEditing(false);
    },
  });

  const deactivate = useMutation({
    mutationFn: () => disciplines.deactivate(disciplineId),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: disciplineKeys.detail(disciplineId),
      });
      setDeactivating(false);
    },
  });

  if (discipline.isPending) return <PageSkeleton />;
  if (discipline.error) {
    return <ErrorNotice error={discipline.error} onRetry={() => discipline.refetch()} />;
  }

  const attributes = discipline.data.data.attributes;

  return (
    <div className="space-y-6">
      <PageHeader
        back={<BackLink to="/disciplines">Disciplinas</BackLink>}
        title={attributes.name}
        meta={attributes.code}
        description={attributes.description || "Sin descripción."}
        actions={
          <>
            <Badge variant={attributes.active ? "secondary" : "outline"}>
              {attributes.active ? "Activa" : "Inactiva"}
            </Badge>
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Editar
            </Button>
            <Button
              variant="ghost"
              size="sm"
              disabled={!attributes.active}
              onClick={() => setDeactivating(true)}
            >
              Desactivar
            </Button>
          </>
        }
      />

      <section className="space-y-3">
        <div className="flex flex-wrap items-start justify-between gap-3">
          <div className="space-y-0.5">
            <h2 className="text-sm font-medium">Modalidades</h2>
            <p className="text-muted-foreground text-xs">
              Variantes de esta disciplina, cada una con sus propios reglamentos.
            </p>
          </div>
          <Button variant="outline" size="sm" onClick={() => setCreatingModality(true)}>
            Nueva modalidad
          </Button>
        </div>

        <ListToolbar
          state={modalityState}
          busy={modalities.isFetching}
          filters={[
            { field: "name", label: "Nombre" },
            { field: "code", label: "Código" },
          ]}
          sortOptions={[
            { value: "name", label: "Nombre" },
            { value: "code", label: "Código" },
            { value: "-created_at", label: "Más recientes" },
          ]}
        />

        {modalities.error ? (
          <ErrorNotice error={modalities.error} onRetry={() => modalities.refetch()} />
        ) : null}
        {modalities.isPending ? <TableSkeleton rows={3} /> : null}

        {modalities.data ? (
          <DataTable<ModalityAttributes & { id: string }>
            rows={modalities.data.data.map((item) => ({
              ...item.attributes,
              id: item.id,
            }))}
            getKey={(row) => row.id}
            filtered={modalityState.hasFilters}
            onClear={modalityState.clearFilters}
            empty="Esta disciplina todavía no tiene modalidades."
            emptyHint="Una modalidad es la variante a la que pertenecen los reglamentos, como el fútbol 11."
            columns={[
              {
                header: "Nombre",
                cell: (row) => (
                  <Link
                    to="/modalities/$modalityId"
                    params={{ modalityId: row.id }}
                    className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                  >
                    <Hint label={row.name} className="block truncate">
                      {row.name}
                    </Hint>
                  </Link>
                ),
              },
              {
                header: "Código",
                cell: (row) => <span className="font-mono text-xs">{row.code}</span>,
              },
              {
                header: "Estado",
                cell: (row) => (
                  <Badge variant={row.active ? "secondary" : "outline"}>
                    {row.active ? "Activa" : "Inactiva"}
                  </Badge>
                ),
                className: "w-auto sm:w-28",
              },
            ]}
          />
        ) : null}

        {modalities.data ? (
          <Pagination
            page={modalityState.page}
            last={lastPage(modalities.data)}
            total={totalOf(modalities.data)}
            onPage={modalityState.setPage}
          />
        ) : null}
      </section>

      <NamedResourceSheet
        open={editing}
        onOpenChange={setEditing}
        title="Editar disciplina"
        initial={{ name: attributes.name, description: attributes.description }}
        submitLabel="Guardar disciplina"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <ConfirmDialog
        open={deactivating}
        onOpenChange={setDeactivating}
        title={`¿Desactivar ${attributes.name}?`}
        description="Las disciplinas inactivas siguen en el catálogo pero desaparecen de los selectores. La API no tiene endpoint para reactivarlas, así que es irreversible."
        confirmLabel="Desactivar"
        isPending={deactivate.isPending}
        error={deactivate.error}
        onConfirm={() => deactivate.mutate()}
      />

      <CreateModalityDialog
        open={creatingModality}
        onOpenChange={setCreatingModality}
        disciplineId={disciplineId}
        onCreated={() => {
          void queryClient.invalidateQueries({
            queryKey: disciplineKeys.modalities(disciplineId),
          });
          setCreatingModality(false);
        }}
      />
    </div>
  );
}

function CreateModalityDialog({
  open,
  onOpenChange,
  disciplineId,
  onCreated,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  disciplineId: string;
  onCreated: () => void;
}) {
  const form = useForm<ModalityInput>({
    resolver: zodResolver(modalitySchema),
    defaultValues: { code: "", name: "", description: "" },
  });

  const create = useMutation({
    mutationFn: (values: ModalityInput) => disciplines.createModality(disciplineId, values),
    onSuccess: () => {
      form.reset();
      onCreated();
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Nueva modalidad</DialogTitle>
          <DialogDescription>
            Las modalidades son únicas dentro de esta disciplina.
          </DialogDescription>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit((values) => create.mutate(values))}>
          <FormField
            label="Código"
            hint="Inmutable y único dentro de la disciplina."
            error={form.formState.errors.code?.message}
          >
            <Input autoFocus placeholder="futbol-11" {...form.register("code")} />
          </FormField>
          <FormField label="Nombre" error={form.formState.errors.name?.message}>
            <Input placeholder="Fútbol 11" {...form.register("name")} />
          </FormField>
          <FormField
            label="Descripción"
            hint="Opcional."
            error={form.formState.errors.description?.message}
          >
            <Textarea rows={3} {...form.register("description")} />
          </FormField>

          {create.error ? <ErrorNotice error={create.error} /> : null}

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={create.isPending}>
              {create.isPending ? <Spinner /> : null}
              Crear modalidad
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
