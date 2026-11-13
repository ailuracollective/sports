import { zodResolver } from "@hookform/resolvers/zod";
import { useEffect, useState } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { DatePicker } from "@/components/app/date-picker";
import { FormField } from "@/components/app/form-field";
import { ErrorNotice } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/shadcn/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/shadcn/select";
import { Spinner } from "@/components/shadcn/spinner";
import { todayISO } from "@/lib/format";

const NONE = "none";
const INSTITUTION_REQUIRED = "Selecciona una institución";
const dateField = z.string().regex(/^\d{4}-\d{2}-\d{2}$/, "Selecciona una fecha");

const assignSchema = z.object({ start_date: dateField });
const endSchema = z.object({ end_date: dateField });

export type AssignAffiliationValues = z.infer<typeof assignSchema> & { institutionId: string };
export type EndAffiliationValues = z.infer<typeof endSchema>;

export function AssignAffiliationDialog({
  open,
  onOpenChange,
  title,
  description,
  institutions,
  submitLabel,
  isPending,
  error,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description: string;
  institutions: Array<{ id: string; name: string }>;
  submitLabel: string;
  isPending: boolean;
  error: unknown;
  onSubmit: (values: AssignAffiliationValues) => void;
}) {
  const [institutionId, setInstitutionId] = useState(NONE);
  const [institutionError, setInstitutionError] = useState<string>();
  const form = useForm<z.infer<typeof assignSchema>>({
    resolver: zodResolver(assignSchema),
    defaultValues: { start_date: todayISO() },
  });

  // react-doctor-disable-next-line react-doctor/no-reset-all-state-on-prop-change
  useEffect(() => {
    if (!open) return;
    form.reset({ start_date: todayISO() });
    // react-doctor-disable-next-line react-doctor/no-adjust-state-on-prop-change
    setInstitutionId(NONE);
    // react-doctor-disable-next-line react-doctor/no-adjust-state-on-prop-change
    setInstitutionError(undefined);
  }, [form, open]);

  const items = institutions.map((institution) => ({
    value: institution.id,
    label: institution.name,
  }));

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{title}</DialogTitle>
          <DialogDescription>{description}</DialogDescription>
        </DialogHeader>

        <form
          className="space-y-4"
          onSubmit={form.handleSubmit((values) => {
            if (institutionId === NONE) {
              setInstitutionError(INSTITUTION_REQUIRED);
              return;
            }
            setInstitutionError(undefined);
            onSubmit({ start_date: values.start_date, institutionId });
          })}
        >
          <FormField
            label="Institución"
            hint="Solo las instituciones activas pueden recibir jugadores."
            error={institutionError}
          >
            {(control) => (
              <Select
                items={items}
                value={institutionId === NONE ? null : institutionId}
                onValueChange={(value) => {
                  setInstitutionId(value ?? NONE);
                  setInstitutionError(undefined);
                }}
              >
                <SelectTrigger className="w-full" {...control}>
                  <SelectValue placeholder="Selecciona una institución" />
                </SelectTrigger>
                <SelectContent>
                  {items.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          </FormField>
          <FormField label="Fecha de inicio" error={form.formState.errors.start_date?.message}>
            {(control) => (
              <Controller
                control={form.control}
                name="start_date"
                render={({ field }) => (
                  <DatePicker
                    {...control}
                    value={field.value}
                    onChange={field.onChange}
                    placeholder="Selecciona la fecha de inicio"
                  />
                )}
              />
            )}
          </FormField>

          {error ? <ErrorNotice error={error} /> : null}

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? <Spinner /> : null}
              {submitLabel}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}

export function EndAffiliationDialog({
  open,
  onOpenChange,
  minDate,
  isPending,
  error,
  onSubmit,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  minDate?: string;
  isPending: boolean;
  error: unknown;
  onSubmit: (values: EndAffiliationValues) => void;
}) {
  const defaultEndDate = minDate && minDate > todayISO() ? minDate : todayISO();
  const form = useForm<z.infer<typeof endSchema>>({
    resolver: zodResolver(endSchema),
    defaultValues: { end_date: defaultEndDate },
  });

  useEffect(() => {
    if (open) form.reset({ end_date: defaultEndDate });
  }, [defaultEndDate, form, open]);

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Finalizar afiliación</DialogTitle>
          <DialogDescription>
            El periodo se conserva como historial y la institución deja de estar activa para este
            jugador.
          </DialogDescription>
        </DialogHeader>

        <form className="space-y-4" onSubmit={form.handleSubmit((values) => onSubmit(values))}>
          <FormField label="Fecha de fin" error={form.formState.errors.end_date?.message}>
            {(control) => (
              <Controller
                control={form.control}
                name="end_date"
                render={({ field }) => (
                  <DatePicker
                    {...control}
                    value={field.value}
                    onChange={field.onChange}
                    placeholder="Selecciona la fecha de fin"
                    minDate={minDate}
                  />
                )}
              />
            )}
          </FormField>

          {error ? <ErrorNotice error={error} /> : null}

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            <Button type="submit" disabled={isPending}>
              {isPending ? <Spinner /> : null}
              Finalizar
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
