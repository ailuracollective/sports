import { cloneElement, isValidElement, useId } from "react";

import { Label } from "@/components/shadcn/label";

export type FieldControl = {
  id: string;
  "aria-invalid": boolean;
  "aria-describedby"?: string;
};

export function FormField({
  label,
  error,
  hint,
  children,
}: {
  label: string;
  error?: string;
  hint?: string;
  children: React.ReactNode | ((control: FieldControl) => React.ReactNode);
}) {
  const id = useId();
  const descriptionId = `${id}-description`;
  const control: FieldControl = {
    id,
    "aria-invalid": Boolean(error),
    "aria-describedby": hint || error ? descriptionId : undefined,
  };

  const field =
    typeof children === "function"
      ? children(control)
      : isValidElement<FieldControl>(children)
        ? cloneElement(children, control)
        : children;

  return (
    <div className="space-y-1.5">
      <Label htmlFor={id}>{label}</Label>
      {field}
      {hint || error ? (
        <div id={descriptionId} className="space-y-1">
          {hint ? <p className="text-muted-foreground text-xs">{hint}</p> : null}
          {error ? (
            <p className="text-destructive text-xs" role="alert">
              {error}
            </p>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
