import { zodResolver } from "@hookform/resolvers/zod";
import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useParams } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { DataTable } from "@/components/app/data-table";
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
import { seasons, championships, type ChampionshipAttributes } from "../api";
import { seasonKeys } from "../queries";

const schema = z.object({
  name: z.string().min(1, "Introduce un nombre").max(120),
});

type CreateInput = z.infer<typeof schema>;

export function SeasonPage() {
  const { seasonId } = useParams({ from: "/_app/seasons/$seasonId" });
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const season = useQuery({
    queryKey: seasonKeys.detail(seasonId),
    queryFn: () => seasons.get(seasonId),
  });
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: ["championships", seasonId, state.query],
    queryFn: () => championships.list(seasonId, state.query),
    placeholderData: keepPreviousData,
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title={season.data?.data.attributes.name ?? "Temporada"}
        description="Campeonatos de la temporada."
        actions={<Button onClick={() => setCreating(true)}>Nuevo campeonato</Button>}
      />

      <ChampionshipDialog
        open={creating}
        onOpenChange={setCreating}
        onCreated={() => {
          void queryClient.invalidateQueries({ queryKey: ["championships", seasonId] });
          setCreating(false);
        }}
        seasonId={seasonId}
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
          <DataTable<ChampionshipAttributes & { id: string }>
            rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
            getKey={(row) => row.id}
            filtered={state.hasFilters}
            onClear={state.clearFilters}
            empty="Todavía no hay campeonatos."
            emptyHint="Un campeonato agrupa competiciones dentro de la temporada."
            emptyAction={
              <Button size="sm" onClick={() => setCreating(true)}>
                Nuevo campeonato
              </Button>
            }
            columns={[
              {
                header: "Nombre",
                cell: (row) => row.name,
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
    </div>
  );
}

function ChampionshipDialog({
  open,
  onOpenChange,
  onCreated,
  seasonId,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreated: () => void;
  seasonId: string;
}) {
  const form = useForm<CreateInput>({
    resolver: zodResolver(schema),
    defaultValues: { name: "" },
  });

  const create = useMutation({
    mutationFn: (values: CreateInput) => championships.create(seasonId, values),
    onSuccess: () => {
      form.reset();
      onCreated();
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Nuevo campeonato</DialogTitle>
          <DialogDescription>
            Un campeonato agrupa competiciones dentro de la temporada.
          </DialogDescription>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit((values) => create.mutate(values))}>
          <FormField label="Nombre" error={form.formState.errors.name?.message}>
            <Input autoFocus placeholder="Campeonato de Liga" {...form.register("name")} />
          </FormField>

          {create.error ? <ErrorNotice error={create.error} /> : null}

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={create.isPending}>
              {create.isPending ? <Spinner /> : null}
              Crear campeonato
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
