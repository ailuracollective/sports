import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { FormSheet } from "@/components/app/form-sheet";
import { FormMessage } from "@/components/app/form-message";
import { Input } from "@/components/shadcn/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/shadcn/select";
import { notifySuccess } from "@/lib/notify";
import { championships } from "../api";
import { seasonKeys } from "../queries";

const schema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Introduce un nombre")
    .max(120, "El nombre admite hasta 120 caracteres"),
  seasonId: z.string().min(1, "Selecciona la temporada"),
});

type Values = z.infer<typeof schema>;

export function ChampionshipSheet({
  open,
  onOpenChange,
  seasons,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  seasons: Array<{ id: string; name: string }>;
}) {
  const queryClient = useQueryClient();
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: { name: "", seasonId: "" },
  });

  useEffect(() => {
    if (open) form.reset({ name: "", seasonId: "" });
  }, [form, open]);

  const create = useMutation({
    mutationFn: (values: Values) => championships.create(values.seasonId, { name: values.name }),
    onSuccess: () => {
      notifySuccess("Campeonato creado", "Ya puedes añadirle competiciones desde su ficha.");
      form.reset();
      void queryClient.invalidateQueries({ queryKey: seasonKeys.championships });
      onOpenChange(false);
    },
  });

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Nuevo campeonato"
      description="Un campeonato agrupa las competiciones de una temporada. Podrás añadirle competiciones después."
      submitLabel="Crear campeonato"
      isPending={create.isPending}
      error={create.error}
      onSubmit={form.handleSubmit((values) => create.mutate(values))}
    >
      <FormField label="Nombre" error={form.formState.errors.name?.message}>
        <Input
          autoFocus
          placeholder="Campeonato Provincial de Fútbol"
          aria-invalid={Boolean(form.formState.errors.name)}
          {...form.register("name")}
        />
      </FormField>

      <FormField
        label="Temporada"
        hint="El campeonato hereda la fecha de referencia de edad de la temporada."
        error={form.formState.errors.seasonId?.message}
      >
        {(control) => (
          <Controller
            control={form.control}
            name="seasonId"
            render={({ field }) => (
              <Select
                items={seasons.map((season) => ({ value: season.id, label: season.name }))}
                value={field.value || null}
                onValueChange={(value) => field.onChange(value ?? "")}
              >
                <SelectTrigger
                  id={control.id}
                  aria-invalid={control["aria-invalid"]}
                  aria-describedby={control["aria-describedby"]}
                  className="w-full"
                >
                  <SelectValue placeholder="Selecciona una temporada" />
                </SelectTrigger>
                <SelectContent>
                  {seasons.map((season) => (
                    <SelectItem key={season.id} value={season.id}>
                      {season.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        )}
      </FormField>

      {seasons.length === 0 ? (
        <FormMessage>
          Todavía no hay temporadas.{" "}
          <Link to="/seasons" className="underline underline-offset-4">
            Crea una temporada
          </Link>{" "}
          antes de añadir campeonatos.
        </FormMessage>
      ) : null}

      <FormMessage>
        Un campeonato puede crearse vacío. No aparece como publicado hasta que tenga al menos una
        competición con su reglamento.
      </FormMessage>
    </FormSheet>
  );
}
