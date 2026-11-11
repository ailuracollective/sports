import { Checkbox } from "@/components/shadcn/checkbox";
import { Input } from "@/components/shadcn/input";
import { ListSkeleton, surfaceClass } from "@/components/app/page";
import { formatParameterType } from "@/lib/format";
import type { CapabilityAttributes, CapabilityParameter } from "@/features/capabilities/api";
import type { Resource } from "@/lib/api/jsonapi";
import type { CapabilityValue } from "../api";

function defaultValue(parameter: CapabilityParameter): unknown {
  if (parameter.type === "boolean") return false;
  if (parameter.type === "integer" || parameter.type === "number") return 0;
  return "";
}

function display(value: unknown): string {
  if (typeof value === "string") return value;
  if (typeof value === "number" || typeof value === "boolean") return String(value);
  return "";
}

function initialValue(capability: Resource<CapabilityAttributes>): CapabilityValue {
  const parameters: Record<string, unknown> = {};
  for (const parameter of capability.attributes.parameters) {
    parameters[parameter.name] = defaultValue(parameter);
  }
  return { code: capability.id, version: capability.attributes.version, parameters };
}

export function CapabilityEditor({
  catalog,
  value,
  onChange,
  disabled = false,
  loading = false,
}: {
  catalog: Array<Resource<CapabilityAttributes>>;
  value: CapabilityValue[];
  onChange: (next: CapabilityValue[]) => void;
  disabled?: boolean;
  loading?: boolean;
}) {
  function find(capability: Resource<CapabilityAttributes>) {
    return value.find((entry) => entry.code === capability.id);
  }

  function toggle(capability: Resource<CapabilityAttributes>, enabled: boolean) {
    if (enabled) {
      onChange([...value, initialValue(capability)]);
      return;
    }
    onChange(value.filter((entry) => entry.code !== capability.id));
  }

  function update(code: string, parameter: string, next: unknown) {
    onChange(
      value.map((entry) =>
        entry.code === code
          ? { ...entry, parameters: { ...entry.parameters, [parameter]: next } }
          : entry,
      ),
    );
  }

  if (loading) {
    return <ListSkeleton rows={4} />;
  }

  if (catalog.length === 0) {
    return <p className="text-muted-foreground text-sm">No hay capacidades registradas.</p>;
  }

  return (
    <ul className={`${surfaceClass} divide-y`}>
      {catalog.map((capability) => {
        const entry = find(capability);
        return (
          <li key={capability.id} className="px-4 py-3">
            <label
              className={
                disabled
                  ? "flex cursor-not-allowed items-start gap-3 opacity-60"
                  : "flex cursor-pointer items-start gap-3"
              }
            >
              <Checkbox
                checked={entry !== undefined}
                disabled={disabled}
                onCheckedChange={(checked) => toggle(capability, checked)}
                className="mt-0.5"
              />
              <span className="min-w-0 flex-1 space-y-0.5">
                <span className="block font-mono text-xs">{capability.id}</span>
                <span className="text-muted-foreground block text-sm">
                  {capability.attributes.name}
                  {capability.attributes.description
                    ? ` — ${capability.attributes.description}`
                    : ""}
                </span>
              </span>
              <span className="text-muted-foreground text-xs tabular-nums">
                v{capability.attributes.version}
              </span>
            </label>

            {entry && capability.attributes.parameters.length > 0 ? (
              <div className="mt-3 grid gap-3 pl-7 sm:grid-cols-2">
                {capability.attributes.parameters.map((parameter) => (
                  <label key={parameter.name} className="space-y-1">
                    <span className="text-xs font-medium">
                      {parameter.name}
                      {parameter.required ? <span className="text-destructive"> *</span> : null}
                      <span className="text-muted-foreground">
                        {" "}
                        · {formatParameterType(parameter.type)}
                      </span>
                    </span>
                    {parameter.type === "boolean" ? (
                      <div>
                        <Checkbox
                          checked={entry.parameters[parameter.name] === true}
                          disabled={disabled}
                          onCheckedChange={(checked) =>
                            update(capability.id, parameter.name, checked)
                          }
                        />
                      </div>
                    ) : (
                      <Input
                        type={
                          parameter.type === "integer" || parameter.type === "number"
                            ? "number"
                            : "text"
                        }
                        step={parameter.type === "number" ? "any" : undefined}
                        disabled={disabled}
                        value={display(entry.parameters[parameter.name])}
                        onChange={(event) =>
                          update(
                            capability.id,
                            parameter.name,
                            parameter.type === "integer"
                              ? Number.parseInt(event.target.value, 10) || 0
                              : parameter.type === "number"
                                ? Number.parseFloat(event.target.value) || 0
                                : event.target.value,
                          )
                        }
                      />
                    )}
                  </label>
                ))}
              </div>
            ) : null}
          </li>
        );
      })}
    </ul>
  );
}
