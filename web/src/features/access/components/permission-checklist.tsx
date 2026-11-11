import { useState } from "react";

import { Checkbox } from "@/components/shadcn/checkbox";
import { Input } from "@/components/shadcn/input";
import { surfaceClass } from "@/components/app/page";
import { Hint } from "@/components/app/hint";
import { ListSkeleton } from "@/components/app/page";
import type { Resource } from "@/lib/api/jsonapi";
import type { PermissionAttributes } from "../api";

export function PermissionChecklist({
  items,
  selected,
  onChange,
  disabled = false,
  loading = false,
}: {
  items: Array<Resource<PermissionAttributes>>;
  selected: Set<string>;
  onChange: (next: Set<string>) => void;
  disabled?: boolean;
  loading?: boolean;
}) {
  const [query, setQuery] = useState("");

  function toggle(id: string, checked: boolean) {
    const next = new Set(selected);
    if (checked) next.add(id);
    else next.delete(id);
    onChange(next);
  }

  if (loading) {
    return <ListSkeleton rows={5} />;
  }

  if (items.length === 0) {
    return <p className="text-muted-foreground text-sm">Todavía no hay nada que asignar.</p>;
  }

  const needle = query.trim().toLowerCase();
  const visible = needle
    ? items.filter(
        (item) =>
          item.attributes.name.toLowerCase().includes(needle) ||
          item.attributes.description.toLowerCase().includes(needle),
      )
    : items;

  return (
    <div className="space-y-3">
      {items.length > 6 ? (
        <Input
          type="search"
          placeholder={`Filtrar ${items.length} entradas`}
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          className="max-w-xs"
          aria-label="Filtrar entradas"
        />
      ) : null}

      <ul className={`${surfaceClass} divide-y`}>
        {visible.map((item) => (
          <li key={item.id}>
            <label
              className={
                disabled
                  ? "flex cursor-not-allowed items-start gap-3 px-4 py-3 opacity-60"
                  : "hover:bg-muted/40 flex cursor-pointer items-start gap-3 px-4 py-3 transition-colors has-[[data-checked]]:bg-muted/40"
              }
            >
              <Checkbox
                checked={selected.has(item.id)}
                disabled={disabled}
                onCheckedChange={(checked) => toggle(item.id, checked)}
                className="mt-0.5"
              />
              <span className="min-w-0 space-y-0.5">
                <Hint label={item.attributes.name} className="block truncate font-mono text-xs">
                  {item.attributes.name}
                </Hint>
                {item.attributes.description ? (
                  <span className="text-muted-foreground block text-sm">
                    {item.attributes.description}
                  </span>
                ) : null}
              </span>
            </label>
          </li>
        ))}
      </ul>

      {visible.length === 0 ? (
        <p className="text-muted-foreground text-sm">Ninguna entrada coincide con “{query}”.</p>
      ) : null}

      <p className="text-muted-foreground text-xs tabular-nums" aria-live="polite">
        {selected.size} de {items.length} seleccionados
      </p>
    </div>
  );
}
