import { zodResolver } from "@hookform/resolvers/zod";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { Controller, useForm } from "react-hook-form";
import { useState } from "react";
import { z } from "zod";

import { DataTable } from "@/components/app/data-table";
import { DatePicker } from "@/components/app/date-picker";
import { FormField } from "@/components/app/form-field";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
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
import { lastPage, totalOf } from "@/lib/api/list";
import { seasons, type SeasonAttributes } from "../api";
import { seasonKeys } from "../queries";

const schema = z.object({
  name: z.string().min(1, "Introduce un nombre").max(120),
  age_reference_date: z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha"),
  start_date: z.string().optional().or(z.literal("")),
  end_date: z.string().optional().or(z.literal("")),
});

type CreateInput = z.infer<typeof schema>;

export function SeasonsPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: seasonKeys.list(state.query),
    queryFn: () => seasons.list(state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Temporadas"
        description="Cada temporada agrupa campeonatos y competiciones, y fija la fecha de referencia con la que se clasifica a los deportistas por edad."
        actions={<Button onClick={() => setCreating(true)}>Nueva temporada</Button>}
      />

      <ListToolbar
        state={state}
        busy={list.isFetching}
        filters={[{ field: "name", label: "Nombre" }]}
        sortOptions={[
          { value: "name", label: "Nombre" },
          { value: "-created_at", label: "Más recientes" },
        ]}
      />

      {list.error ? <ErrorNotice error={list.error} onRetry={() => list.refetch()} /> : null}
      {list.isPending ? <TableSkeleton /> : null}

      {list.data ? (
        <>
          <DataTable<SeasonAttributes & { id: string }>
            rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
            getKey={(row) => row.id}
            filtered={state.hasFilters}
            onClear={state.clearFilters}
            empty="Todavía no hay temporadas."
            emptyHint="Una temporada define la fecha de referencia de edad y el periodo de competición."
            emptyAction={
              <Button size="sm" onClick={() => setCreating(true)}>
                Nueva temporada
              </Button>
            }
            columns={[
              {
                header: "Nombre",
                cell: (row) => (
                  <Link
                    to="/seasons/$seasonId"
                    params={{ seasonId: row.id }}
                    className="inline-block max-w-md font-medium underline-offset-4 hover:underline"
                  >
                    {row.name}
                  </Link>
                ),
              },
              {
                header: "Fecha de referencia",
                cell: (row) => row.age_reference_date,
              },
              {
                header: "Periodo",
                cell: (row) =>
                  row.start_date || row.end_date
                    ? `${row.start_date || "—"} → ${row.end_date || "—"}`
                    : "—",
              },
            ]}
          />
          <Pagination
            page={state.page}
            last={lastPage(list.data)}
            total={totalOf(list.data)}
            onPage={state.setPage}
          />
        </>
      ) : null}

      <CreateSeasonDialog
        open={creating}
        onOpenChange={setCreating}
        onCreated={() => {
          void queryClient.invalidateQueries({ queryKey: seasonKeys.all });
          setCreating(false);
        }}
      />
    </div>
  );
}

function CreateSeasonDialog({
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
    defaultValues: { name: "", age_reference_date: "", start_date: "", end_date: "" },
  });

  const create = useMutation({
    mutationFn: (values: CreateInput) =>
      seasons.create({
        name: values.name,
        age_reference_date: values.age_reference_date,
        start_date: values.start_date || undefined,
        end_date: values.end_date || undefined,
      }),
    onSuccess: () => {
      form.reset();
      onCreated();
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Nueva temporada</DialogTitle>
          <DialogDescription>
            La fecha de referencia clasifica a los deportistas por edad; el periodo acota la
            temporada.
          </DialogDescription>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit((values) => create.mutate(values))}>
          <FormField label="Nombre" error={form.formState.errors.name?.message}>
            <Input autoFocus placeholder="Temporada 2026/27" {...form.register("name")} />
          </FormField>
          <FormField
            label="Fecha de referencia de edad"
            hint="Se usa para clasificar a los deportistas por edad en esta temporada."
            error={form.formState.errors.age_reference_date?.message}
          >
            {(control) => (
              <Controller
                control={form.control}
                name="age_reference_date"
                render={({ field }) => (
                  <DatePicker
                    {...control}
                    value={field.value}
                    onChange={field.onChange}
                    placeholder="Selecciona la fecha de referencia"
                  />
                )}
              />
            )}
          </FormField>
          <div className="grid grid-cols-2 gap-3">
            <FormField label="Fecha de inicio" error={form.formState.errors.start_date?.message}>
              {(control) => (
                <Controller
                  control={form.control}
                  name="start_date"
                  render={({ field }) => (
                    <DatePicker
                      {...control}
                      value={field.value ?? ""}
                      onChange={field.onChange}
                      placeholder="Inicio"
                    />
                  )}
                />
              )}
            </FormField>
            <FormField label="Fecha de fin" error={form.formState.errors.end_date?.message}>
              {(control) => (
                <Controller
                  control={form.control}
                  name="end_date"
                  render={({ field }) => (
                    <DatePicker
                      {...control}
                      value={field.value ?? ""}
                      onChange={field.onChange}
                      placeholder="Fin"
                    />
                  )}
                />
              )}
            </FormField>
          </div>

          {create.error ? <ErrorNotice error={create.error} /> : null}

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={create.isPending}>
              {create.isPending ? <Spinner /> : null}
              Crear temporada
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
