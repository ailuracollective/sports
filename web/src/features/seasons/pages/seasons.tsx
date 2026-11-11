import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { DataTable } from "@/components/app/data-table";
import { ListToolbar, Pagination, useListState } from "@/components/app/list-controls";
import { ErrorNotice, PageHeader, TableSkeleton } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/shadcn/dialog";
import { DatePicker } from "@/components/app/date-picker";
import { Input } from "@/components/shadcn/input";
import { Spinner } from "@/components/shadcn/spinner";
import { lastPage, totalOf } from "@/lib/api/list";
import { seasons, type SeasonAttributes } from "../api";
import { seasonKeys } from "../queries";

export function SeasonsPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const [name, setName] = useState("");
  const [date, setDate] = useState("");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const state = useListState({ sort: "name" });
  const list = useQuery({
    queryKey: seasonKeys.list(state.query),
    queryFn: () => seasons.list(state.query),
    placeholderData: keepPreviousData,
  });

  const create = useMutation({
    mutationFn: () =>
      seasons.create({ name, age_reference_date: date, start_date: startDate, end_date: endDate }),
    onSuccess: () => {
      setCreating(false);
      setName("");
      setDate("");
      setStartDate("");
      setEndDate("");
      void queryClient.invalidateQueries({ queryKey: seasonKeys.all });
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="Temporadas"
        description="Temporadas y su fecha de referencia de edad."
        actions={<Button onClick={() => setCreating(true)}>Nueva temporada</Button>}
      />

      <Dialog open={creating} onOpenChange={setCreating}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Nueva temporada</DialogTitle>
          </DialogHeader>
          <div className="space-y-3">
            <Input placeholder="Nombre" value={name} onChange={(e) => setName(e.target.value)} />
            <DatePicker value={date} onChange={setDate} placeholder="Fecha de referencia" />
            <DatePicker value={startDate} onChange={setStartDate} placeholder="Fecha de inicio" />
            <DatePicker value={endDate} onChange={setEndDate} placeholder="Fecha de fin" />
            {create.error ? <ErrorNotice error={create.error} /> : null}
          </div>
          <DialogFooter>
            <Button variant="ghost" onClick={() => setCreating(false)}>
              Cancelar
            </Button>
            <Button disabled={create.isPending} onClick={() => create.mutate()}>
              {create.isPending ? <Spinner /> : null}
              Crear
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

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
            columns={[
              {
                header: "Nombre",
                cell: (row) => (
                  <Link
                    to="/seasons/$seasonId"
                    params={{ seasonId: row.id }}
                    className="font-medium underline-offset-4 hover:underline"
                  >
                    {row.name}
                  </Link>
                ),
              },
              {
                header: "Fecha de referencia",
                cell: (row) => row.age_reference_date,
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
