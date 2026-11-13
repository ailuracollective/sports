import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { FormSheet } from "@/components/app/form-sheet";
import { Input } from "@/components/shadcn/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/shadcn/select";
import { Textarea } from "@/components/shadcn/textarea";
import { notifySuccess } from "@/lib/notify";
import { teams } from "../api";
import { organizationKeys } from "../queries";

const schema = z.object({
  institutionId: z.string().min(1, "Selecciona una institución"),
  name: z
    .string()
    .trim()
    .min(1, "Introduce un nombre")
    .max(120, "El nombre admite hasta 120 caracteres"),
  description: z.string().trim().max(255, "La descripción admite hasta 255 caracteres"),
});

type Values = z.infer<typeof schema>;

export function TeamSheet({
  open,
  onOpenChange,
  institutions,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  institutions: Array<{ id: string; name: string }>;
}) {
  const queryClient = useQueryClient();
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { institutionId: "", name: "", description: "" },
  });

  useEffect(() => {
    if (open) form.reset({ institutionId: "", name: "", description: "" });
  }, [form, open]);

  const create = useMutation({
    mutationFn: (values: Values) =>
      teams.create(values.institutionId, {
        name: values.name,
        description: values.description || undefined,
      }),
    onSuccess: (document) => {
      notifySuccess(
        "Equipo creado",
        `${document.data.attributes.name} ya está listo para recibir jugadores.`,
      );
      form.reset();
      void queryClient.invalidateQueries({ queryKey: organizationKeys.allTeamsRoot });
      onOpenChange(false);
    },
  });

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Nuevo equipo"
      description="Un equipo pertenece a una institución y reúne a los jugadores que compiten con ella."
      submitLabel="Crear equipo"
      isPending={create.isPending}
      error={create.error}
      onSubmit={form.handleSubmit((values) => create.mutate(values))}
    >
      <FormField label="Institución" error={form.formState.errors.institutionId?.message}>
        {(control) => (
          <Controller
            control={form.control}
            name="institutionId"
            render={({ field }) => (
              <Select
                items={institutions.map((institution) => ({
                  value: institution.id,
                  label: institution.name,
                }))}
                value={field.value || null}
                onValueChange={(value) => field.onChange(value ?? "")}
              >
                <SelectTrigger
                  id={control.id}
                  aria-invalid={control["aria-invalid"]}
                  aria-describedby={control["aria-describedby"]}
                  className="w-full"
                >
                  <SelectValue placeholder="Selecciona una institución" />
                </SelectTrigger>
                <SelectContent>
                  {institutions.map((institution) => (
                    <SelectItem key={institution.id} value={institution.id}>
                      {institution.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        )}
      </FormField>

      <FormField label="Nombre" error={form.formState.errors.name?.message}>
        <Input
          autoFocus
          placeholder="Sub 15"
          aria-invalid={Boolean(form.formState.errors.name)}
          {...form.register("name")}
        />
      </FormField>

      <FormField
        label="Descripción"
        hint="Opcional. Ayuda a distinguir equipos de la misma institución."
        error={form.formState.errors.description?.message}
      >
        <Textarea
          rows={3}
          placeholder="Equipo juvenil de la institución."
          {...form.register("description")}
        />
      </FormField>
    </FormSheet>
  );
}
