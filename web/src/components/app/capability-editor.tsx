import { Checkbox } from "@/components/shadcn/checkbox";
import { Input } from "@/components/shadcn/input";
import type {
  CapabilityAttributes,
  CapabilityParameter,
  CapabilityValue,
} from "@/lib/api/resources";
import type { Resource } from "@/lib/api/jsonapi";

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
}: {
  catalog: Array<Resource<CapabilityAttributes>>;
  value: CapabilityValue[];
  onChange: (next: CapabilityValue[]) => void;
  disabled?: boolean;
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

  if (catalog.length === 0) {
    return <p className="text-muted-foreground text-sm">No capabilities registered.</p>;
  }

  return (
    <div className="space-y-3">
      {catalog.map((capability) => {
        const entry = find(capability);
        return (
          <div key={capability.id} className="rounded-2xl border p-3">
            <label className="flex cursor-pointer items-start gap-2">
              <Checkbox
                checked={entry !== undefined}
                disabled={disabled}
                onCheckedChange={(checked) => toggle(capability, checked)}
              />
              <span>
                <span className="block font-mono text-xs">{capability.id}</span>
                <span className="text-muted-foreground block text-xs">
                  v{capability.attributes.version} · {capability.attributes.name}
                </span>
              </span>
            </label>

            {entry ? (
              <div className="mt-3 grid gap-2 sm:grid-cols-2">
                {capability.attributes.parameters.map((parameter) => (
                  <label key={parameter.name} className="space-y-1">
                    <span className="text-xs font-medium">
                      {parameter.name}
                      {parameter.required ? " *" : ""}
                    </span>
                    {parameter.type === "boolean" ? (
                      <Checkbox
                        checked={entry.parameters[parameter.name] === true}
                        disabled={disabled}
                        onCheckedChange={(checked) =>
                          update(capability.id, parameter.name, checked)
                        }
                      />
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
          </div>
        );
      })}
    </div>
  );
}
