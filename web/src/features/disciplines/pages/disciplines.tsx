import { zodResolver } from "@hookform/resolvers/zod";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { DataTable } from "@/components/app/data-table";
import { FormField } from "@/components/app/form-field";
import { Hint } from "@/components/app/hint";
import { ListToolbar, Pagination, useListSearch } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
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
import { disciplines, type DisciplineAttributes } from "../api";
import { disciplineKeys } from "../queries";

const schema = z.object({
  code: z
    .string()
    .min(2, "Mínimo 2 caracteres")
    .max(64)
    .regex(/^[a-z][a-z0-9_-]*$/, "Minúsculas, dígitos, _ o -"),
  name: z.string().min(1, "Introduce un nombre").max(120),
  description: z.string().max(255).optional(),
});

type CreateInput = z.infer<typeof schema>;

export function DisciplinesPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const state = useListSearch({ sort: "name", filterFields: { code: "code" } });
  const list = useQuery({
    queryKey: disciplineKeys.list(state.query),
    queryFn: () => disciplines.list(state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Disciplinas"
        description="El catálogo del que cuelga cada regla. Cada disciplina agrupa sus modalidades; el código es inmutable."
        actions={<Button onClick={() => setCreating(true)}>Nueva disciplina</Button>}
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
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

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <DataTable<DisciplineAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          filtered={state.hasFilters}
          onClear={state.clearFilters}
          empty="Todavía no hay disciplinas."
          emptyHint="Una disciplina es la cima del catálogo: agrupa modalidades y de ellas cuelgan los reglamentos."
          emptyAction={
            <Button size="sm" onClick={() => setCreating(true)}>
              Nueva disciplina
            </Button>
          }
          columns={[
            {
              header: "Nombre",
              cell: (row) => (
                <Link
                  to="/disciplines/$disciplineId"
                  params={{ disciplineId: row.id }}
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
              header: "Descripción",
              cell: (row) => (
                <Hint
                  label={row.description || undefined}
                  className="text-muted-foreground block max-w-md truncate"
                >
                  {row.description || "—"}
                </Hint>
              ),
              className: "hidden sm:table-cell",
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
            {
              header: "Origen",
              cell: (row) => (
                <span className="text-muted-foreground text-xs">
                  {row.source === "builtin" ? "Integrada" : "Personalizada"}
                </span>
              ),
              className: "hidden w-32 md:table-cell",
            },
          ]}
        />
      ) : null}

      {list.data ? (
        <Pagination
          page={state.page}
          last={lastPage(list.data)}
          total={totalOf(list.data)}
          onPage={state.setPage}
        />
      ) : null}

      <CreateDisciplineDialog
        open={creating}
        onOpenChange={setCreating}
        onCreated={() => {
          void queryClient.invalidateQueries({ queryKey: disciplineKeys.all });
          setCreating(false);
        }}
      />
    </div>
  );
}

function CreateDisciplineDialog({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreated: () => void;
}) {
  const form = useForm<CreateInput>({
    resolver: zodResolver(schema),
    defaultValues: { code: "", name: "", description: "" },
  });

  const create = useMutation({
    mutationFn: (values: CreateInput) => disciplines.create(values),
    onSuccess: () => {
      form.reset();
      onCreated();
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Nueva disciplina</DialogTitle>
          <DialogDescription>
            El código es permanente. Elígelo tal como lo dirá la gente.
          </DialogDescription>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit((values) => create.mutate(values))}>
          <FormField
            label="Código"
            hint="Inmutable y único. Minúsculas, dígitos, _ o -."
            error={form.formState.errors.code?.message}
          >
            <Input autoFocus placeholder="futbol" {...form.register("code")} />
          </FormField>
          <FormField label="Nombre" error={form.formState.errors.name?.message}>
            <Input placeholder="Fútbol" {...form.register("name")} />
          </FormField>
          <FormField
            label="Descripción"
            hint="Opcional. Se muestra en el catálogo."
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
              Crear disciplina
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
