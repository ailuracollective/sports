import { useEffect, useRef, useState } from "react";
import { HugeiconsIcon } from "@hugeicons/react";
import { Search01Icon } from "@hugeicons/core-free-icons";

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
import type { ListSearchState } from "./list-search";

export { useListSearch, type ListSearchState } from "./list-search";

export type SortOption = { value: string; label: string };
export type FilterField = { field: string; label: string; placeholder?: string };
export type FilterSelect = {
  label: string;
  value: string;
  placeholder: string;
  options: Array<{ value: string; label: string }>;
  onChange: (value: string) => void;
};

/** The subset of a list state the toolbar and pagination need. */
export type ToolbarState = {
  sort?: string;
  size: PageSize;
  filters: Record<string, string>;
  hasFilters: boolean;
  setPage: (page: number) => void;
  setSize: (size: PageSize) => void;
  setSort: (sort: string | undefined) => void;
  setFilter: (field: string, value: string) => void;
  clearFilters: () => void;
};

function useDebounced<T>(value: T, delay = 300) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const id = window.setTimeout(() => setDebounced(value), delay);
    return () => window.clearTimeout(id);
  }, [value, delay]);
  return debounced;
}

/**
 * In-memory list state for screens that have not moved to URL search yet.
 * New collection pages should use `useListSearch` from `list-search.ts`.
 */
export function useListState(options: { sort?: string } = {}) {
  const [page, setPage] = useState(1);
  const [size, setSize] = useState<PageSize>(10);
  const [sort, setSort] = useState(options.sort);
  const [filters, setFilters] = useState<Record<string, string>>({});
  const debouncedFilters = useDebounced(filters);

  const query: ListQuery = { page, size, sort, filter: debouncedFilters };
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

/** Keeps typing local and only writes the URL after the user pauses. */
function DebouncedInput({
  value,
  onChange,
  placeholder,
  withIcon,
}: {
  value: string;
  onChange: (value: string) => void;
  placeholder: string;
  withIcon: boolean;
}) {
  const [local, setLocal] = useState(value);
  const onChangeRef = useRef(onChange);
  useEffect(() => {
    onChangeRef.current = onChange;
  });

  // react-doctor-disable-next-line react-doctor/no-mirror-prop-effect
  useEffect(() => setLocal(value), [value]);

  useEffect(() => {
    const id = window.setTimeout(() => {
      if (local !== value) onChangeRef.current(local);
    }, 300);
    return () => window.clearTimeout(id);
  }, [local, value]);

  return (
    <span className="relative">
      {withIcon ? (
        <HugeiconsIcon
          icon={Search01Icon}
          strokeWidth={2}
          className="text-muted-foreground pointer-events-none absolute top-2.5 left-2.5 size-4"
        />
      ) : null}
      <Input
        type="search"
        autoComplete="off"
        value={local}
        onChange={(event) => setLocal(event.target.value)}
        placeholder={placeholder}
        className={withIcon ? "h-9 w-full pl-8 sm:w-64" : "h-9 w-full sm:w-48"}
      />
    </span>
  );
}

export function ListToolbar({
  state,
  filters,
  sortOptions,
  selects,
  busy = false,
  searchPlaceholder = "Buscar",
}: {
  state: ToolbarState | ListSearchState;
  filters?: FilterField[];
  sortOptions?: SortOption[];
  selects?: FilterSelect[];
  busy?: boolean;
  searchPlaceholder?: string;
}) {
  const resolvedFilters = filters ?? [];
  const resolvedSortOptions = sortOptions ?? [];
  const resolvedSelects = selects ?? [];
  return (
    <div className="space-y-2">
      <div className="grid grid-cols-2 items-end gap-2 sm:flex sm:flex-wrap" aria-busy={busy}>
        {resolvedFilters.map((filter, index) => (
          <label key={filter.field} className="grid gap-1">
            <span className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
              {filter.label}
            </span>
            <DebouncedInput
              value={state.filters[filter.field] ?? ""}
              onChange={(value) => state.setFilter(filter.field, value)}
              placeholder={filter.placeholder ?? searchPlaceholder}
              withIcon={index === 0}
            />
          </label>
        ))}

        {resolvedSelects.map((select) => (
          <label key={select.label} className="grid gap-1">
            <span className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
              {select.label}
            </span>
            <Select
              items={[
                { value: "__all__", label: select.placeholder },
                ...select.options.filter((option) => option.value !== ""),
              ]}
              value={select.value || "__all__"}
              onValueChange={(value) => select.onChange(value === "__all__" ? "" : (value ?? ""))}
            >
              <SelectTrigger aria-label={select.label} className="h-9 w-full sm:w-auto sm:min-w-44">
                <SelectValue placeholder={select.placeholder} />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__all__">{select.placeholder}</SelectItem>
                {select.options
                  .filter((option) => option.value !== "")
                  .map((option) => (
                    <SelectItem key={option.value} value={option.value}>
                      {option.label}
                    </SelectItem>
                  ))}
              </SelectContent>
            </Select>
          </label>
        ))}

        {resolvedSortOptions.length > 0 ? (
          <label className="grid gap-1">
            <span className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
              Orden
            </span>
            <Select
              items={sortOptions}
              value={state.sort ?? null}
              onValueChange={(value) => state.setSort(value ?? undefined)}
            >
              <SelectTrigger aria-label="Orden" className="h-9 w-full sm:w-auto sm:min-w-40">
                <SelectValue placeholder="Orden" />
              </SelectTrigger>
              <SelectContent>
                {resolvedSortOptions.map((option) => (
                  <SelectItem key={option.value} value={option.value}>
                    {option.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </label>
        ) : null}

        <label className="grid gap-1 sm:ml-auto">
          <span className="text-muted-foreground text-[10px] font-semibold tracking-[0.1em] uppercase">
            Filas
          </span>
          <Select
            items={PAGE_SIZES.map((size) => ({ value: String(size), label: `${size} por página` }))}
            value={String(state.size)}
            onValueChange={(value) => state.setSize(Number(value) as PageSize)}
          >
            <SelectTrigger aria-label="Filas por página" className="h-9 w-full sm:w-auto">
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

      {resolvedFilters.length > 1 ? (
        <p className="text-muted-foreground text-[11px]">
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
      <p
        className="text-muted-foreground font-mono text-[10px] tracking-[0.04em]"
        aria-live="polite"
      >
        {summary}
      </p>
      <div className="flex gap-1.5">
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
