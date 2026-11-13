import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { FormSheet } from "@/components/app/form-sheet";
import { Input } from "@/components/shadcn/input";
import { notifySuccess } from "@/lib/notify";
import { championships } from "../api";
import { seasonKeys } from "../queries";

const schema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Introduce un nombre")
    .max(120, "El nombre admite hasta 120 caracteres"),
});

type Values = z.infer<typeof schema>;

export function ChampionshipEditSheet({
  open,
  onOpenChange,
  championshipId,
  initialName,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  championshipId: string;
  initialName: string;
}) {
  const queryClient = useQueryClient();
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { name: initialName },
  });

  useEffect(() => {
    if (open) form.reset({ name: initialName });
  }, [form, initialName, open]);

  const update = useMutation({
    mutationFn: (values: Values) => championships.update(championshipId, values),
    onSuccess: (document) => {
      notifySuccess("Campeonato actualizado", `Ahora se llama ${document.data.attributes.name}.`);
      void queryClient.invalidateQueries({ queryKey: seasonKeys.championship(championshipId) });
      void queryClient.invalidateQueries({ queryKey: seasonKeys.championships });
      onOpenChange(false);
    },
  });

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Editar campeonato"
      description="Cambia el nombre visible. La temporada no se puede mover."
      submitLabel="Guardar cambios"
      isPending={update.isPending}
      error={update.error}
      onSubmit={form.handleSubmit((values) => update.mutate(values))}
    >
      <FormField label="Nombre" error={form.formState.errors.name?.message}>
        <Input
          autoFocus
          aria-invalid={Boolean(form.formState.errors.name)}
          {...form.register("name")}
        />
      </FormField>
    </FormSheet>
  );
}
