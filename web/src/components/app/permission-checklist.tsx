import { Checkbox } from "@/components/shadcn/checkbox";
import type { PermissionAttributes } from "@/lib/api/resources";
import type { Resource } from "@/lib/api/jsonapi";

export function PermissionChecklist({
  items,
  selected,
  onChange,
  disabled = false,
}: {
  items: Array<Resource<PermissionAttributes>>;
  selected: Set<string>;
  onChange: (next: Set<string>) => void;
  disabled?: boolean;
}) {
  function toggle(id: string, checked: boolean) {
    const next = new Set(selected);
    if (checked) next.add(id);
    else next.delete(id);
    onChange(next);
  }

  if (items.length === 0) {
    return <p className="text-muted-foreground text-sm">Nothing to assign yet.</p>;
  }

  return (
    <div className="grid gap-2 sm:grid-cols-2">
      {items.map((item) => (
        <label
          key={item.id}
          className="hover:bg-muted/60 flex cursor-pointer items-start gap-2 rounded-xl border p-3"
        >
          <Checkbox
            checked={selected.has(item.id)}
            disabled={disabled}
            onCheckedChange={(checked) => toggle(item.id, checked)}
          />
          <span className="min-w-0">
            <span className="block font-mono text-xs">{item.attributes.name}</span>
            {item.attributes.description ? (
              <span className="text-muted-foreground block text-xs">
                {item.attributes.description}
              </span>
            ) : null}
          </span>
        </label>
      ))}
    </div>
  );
}
