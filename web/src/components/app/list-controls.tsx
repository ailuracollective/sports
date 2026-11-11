import { useEffect, useState } from "react";

import { Button } from "@/components/shadcn/button";
import { Input } from "@/components/shadcn/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/shadcn/select";
import { Spinner } from "@/components/shadcn/spinner";
import { PAGE_SIZES, type ListQuery, type PageSize } from "@/lib/api/list";

export type SortOption = { value: string; label: string };
export type FilterField = { field: string; label: string };

function useDebounced<T>(value: T, delay = 300) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const id = window.setTimeout(() => setDebounced(value), delay);
    return () => window.clearTimeout(id);
  }, [value, delay]);
  return debounced;
}

/** Page, page size, sort and filters of a collection, reset to page one on change. */
export function useListState(options: { sort?: string } = {}) {
  const [page, setPage] = useState(1);
  const [size, setSize] = useState<PageSize>(10);
  const [sort, setSort] = useState(options.sort);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const debouncedFilters = useDebounced(filters);

  const query: ListQuery = { page, size, sort, filter: debouncedFilters };
  // Matches the query that is on screen, so the empty state and the clear
  // button never describe a request that has not happened yet.
  const hasFilters = Object.values(debouncedFilters).some((value) => value.trim() !== "");

  return {
    query,
    page,
    size,
    sort,
    filters,
    hasFilters,
    setPage,
    setSize(next: PageSize) {
      setPage(1);
      setSize(next);
    },
    setSort(next: string | undefined) {
      setPage(1);
      setSort(next);
    },
    setFilter(field: string, value: string) {
      setPage(1);
      setFilters((current) => ({ ...current, [field]: value }));
    },
    clearFilters: () => {
      setPage(1);
      setFilters({});
    },
  };
}

export type ListState = ReturnType<typeof useListState>;

export function ListToolbar({
  state,
  filters = [],
  sortOptions = [],
  busy = false,
}: {
  state: ListState;
  filters?: FilterField[];
  sortOptions?: SortOption[];
  busy?: boolean;
}) {
  return (
    <div className="space-y-2">
      <div className="grid grid-cols-2 items-end gap-3 sm:flex sm:flex-wrap" aria-busy={busy}>
        {filters.map((filter) => (
          <label key={filter.field} className="grid gap-1">
            <span className="text-muted-foreground text-xs font-medium">{filter.label}</span>
            <Input
              type="search"
              autoComplete="off"
              value={state.filters[filter.field] ?? ""}
              onChange={(event) => state.setFilter(filter.field, event.target.value)}
              className="w-full sm:max-w-60"
            />
          </label>
        ))}

        {sortOptions.length > 0 ? (
          <label className="grid gap-1">
            <span className="text-muted-foreground text-xs font-medium">Orden</span>
            <Select
              items={sortOptions}
              value={state.sort ?? null}
              onValueChange={(value) => state.setSort(value ?? undefined)}
            >
              <SelectTrigger className="w-full sm:w-auto sm:min-w-40">
                <SelectValue placeholder="Orden" />
              </SelectTrigger>
              <SelectContent>
                {sortOptions.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </label>
        ) : null}

        <label className="grid gap-1 sm:ml-auto">
          <span className="text-muted-foreground text-xs font-medium">Filas</span>
          <Select
            items={PAGE_SIZES.map((size) => ({ value: String(size), label: `${size} por página` }))}
            value={String(state.size)}
            onValueChange={(value) => state.setSize(Number(value) as PageSize)}
          >
            <SelectTrigger className="w-full sm:w-auto">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {PAGE_SIZES.map((size) => (
                <SelectItem key={size} value={String(size)}>
                  {size} por página
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </label>

        {state.hasFilters ? (
          <Button variant="ghost" size="sm" onClick={state.clearFilters}>
            Limpiar
          </Button>
        ) : null}

        {busy ? <Spinner className="text-muted-foreground size-4" aria-hidden="true" /> : null}
        <span className="sr-only" aria-live="polite">
          {busy ? "Actualizando resultados" : ""}
        </span>
      </div>

      {filters.length > 1 ? (
        <p className="text-muted-foreground text-xs">
          Los filtros se combinan: vacía uno para ampliar la búsqueda.
        </p>
      ) : null}
    </div>
  );
}

export function Pagination({
  page,
  last,
  total,
  onPage,
}: {
  page: number;
  last: number;
  total?: number;
  onPage: (page: number) => void;
}) {
  if (last <= 1 && total === undefined) return null;
  const summary =
    total === undefined
      ? `Página ${page} de ${last}`
      : `${total} en total · página ${page} de ${last}`;

  return (
    <nav className="flex flex-wrap items-center justify-between gap-2" aria-label="Paginación">
      <p className="text-muted-foreground text-xs tabular-nums" aria-live="polite">
        {summary}
      </p>
      <div className="flex gap-2">
        <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => onPage(page - 1)}>
          Anterior
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={page >= last}
          onClick={() => onPage(page + 1)}
        >
          Siguiente
        </Button>
      </div>
    </nav>
  );
}
