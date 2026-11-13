import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Controller, useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { FormMessage } from "@/components/app/form-message";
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
import { relationshipId } from "@/lib/api/jsonapi";
import { notifySuccess } from "@/lib/notify";
import { disciplines } from "@/features/disciplines/api";
import { disciplineKeys } from "@/features/disciplines/queries";
import { rulesets } from "@/features/rulesets/api";
import { rulesetKeys } from "@/features/rulesets/queries";
import { competitions } from "../api";
import { seasonKeys } from "../queries";

const schema = z.object({
  name: z
    .string()
    .trim()
    .min(1, "Introduce un nombre")
    .max(120, "El nombre admite hasta 120 caracteres"),
  disciplineId: z.string().min(1, "Selecciona una disciplina"),
  modalityId: z.string().min(1, "Selecciona una modalidad"),
  rulesetId: z.string().min(1, "Selecciona un reglamento"),
  versionId: z.string().min(1, "Selecciona una revisión publicada"),
  policy: z.string().refine(
    (value) => {
      if (!value.trim()) return true;
      try {
        const parsed: unknown = JSON.parse(value);
        return typeof parsed === "object" && parsed !== null && !Array.isArray(parsed);
      } catch {
        return false;
      }
    },
    { message: "La política debe ser un objeto JSON válido, por ejemplo {}" },
  ),
});

type Values = z.infer<typeof schema>;

export function CompetitionSheet({
  open,
  onOpenChange,
  championshipId,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  championshipId: string;
}) {
  const queryClient = useQueryClient();
  const form = useForm<Values>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: "",
      disciplineId: "",
      modalityId: "",
      rulesetId: "",
      versionId: "",
      policy: "",
    },
  });

  useEffect(() => {
    if (open) {
      form.reset({
        name: "",
        disciplineId: "",
        modalityId: "",
        rulesetId: "",
        versionId: "",
        policy: "",
      });
    }
  }, [form, open]);

  const disciplineId = form.watch("disciplineId");
  const modalityId = form.watch("modalityId");
  const rulesetId = form.watch("rulesetId");

  const disciplineList = useQuery({
    queryKey: disciplineKeys.list({ page: 1, size: 100, sort: "name" }),
    queryFn: () => disciplines.list({ page: 1, size: 100, sort: "name" }),
    enabled: open,
  });
  const modalityList = useQuery({
    queryKey: disciplineKeys.allModalities(disciplineId),
    queryFn: () => disciplines.allModalities(disciplineId),
    enabled: open && Boolean(disciplineId),
  });
  const rulesetList = useQuery({
    queryKey: rulesetKeys.allRulesets,
    queryFn: () => rulesets.all(),
    enabled: open,
  });
  const versionList = useQuery({
    queryKey: rulesetKeys.versionList(rulesetId, { page: 1, size: 100, sort: "-revision" }),
    queryFn: () => rulesets.versions(rulesetId, { page: 1, size: 100, sort: "-revision" }),
    enabled: open && Boolean(rulesetId),
  });

  const rulesetOptions =
    rulesetList.data?.data
      .filter((item) => relationshipId(item.relationships, "modality") === modalityId)
      .map((item) => ({
        id: item.id,
        name: `${item.attributes.name} · ${item.attributes.code}`,
      })) ?? [];
  const versionOptions =
    versionList.data?.data
      .filter((item) => item.attributes.state === "published")
      .map((item) => ({
        id: item.id,
        name: `Revisión ${item.attributes.revision} · Publicada`,
      })) ?? [];

  const create = useMutation({
    mutationFn: (values: Values) =>
      competitions.create(championshipId, {
        name: values.name,
        modality_id: values.modalityId,
        ruleset_version_id: values.versionId,
        policy: values.policy.trim() || undefined,
      }),
    onSuccess: () => {
      notifySuccess("Competición creada", "Quedó ligada a la revisión publicada del reglamento.");
      form.reset();
      void queryClient.invalidateQueries({
        queryKey: seasonKeys.competitions(championshipId),
      });
      void queryClient.invalidateQueries({ queryKey: seasonKeys.allChampionships });
      onOpenChange(false);
    },
  });

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Nueva competición"
      description="Una competición fija su modalidad y la revisión publicada del reglamento con la que se juega."
      submitLabel="Crear competición"
      isPending={create.isPending}
      error={create.error}
      onSubmit={form.handleSubmit((values) => create.mutate(values))}
    >
      <FormField label="Nombre" error={form.formState.errors.name?.message}>
        <Input
          autoFocus
          placeholder="Serie A"
          aria-invalid={Boolean(form.formState.errors.name)}
          {...form.register("name")}
        />
      </FormField>

      <FormField label="Disciplina" error={form.formState.errors.disciplineId?.message}>
        {(control) => (
          <Controller
            control={form.control}
            name="disciplineId"
            render={({ field }) => (
              <Select
                items={
                  disciplineList.data?.data.map((item) => ({
                    value: item.id,
                    label: item.attributes.name,
                  })) ?? []
                }
                value={field.value || null}
                onValueChange={(value) => {
                  field.onChange(value ?? "");
                  form.setValue("modalityId", "");
                  form.setValue("rulesetId", "");
                  form.setValue("versionId", "");
                }}
              >
                <SelectTrigger
                  id={control.id}
                  aria-invalid={control["aria-invalid"]}
                  aria-describedby={control["aria-describedby"]}
                  className="w-full"
                >
                  <SelectValue placeholder="Selecciona una disciplina" />
                </SelectTrigger>
                <SelectContent>
                  {disciplineList.data?.data.map((item) => (
                    <SelectItem key={item.id} value={item.id}>
                      {item.attributes.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        )}
      </FormField>

      <FormField
        label="Modalidad"
        hint={disciplineId ? undefined : "Elige primero una disciplina."}
        error={form.formState.errors.modalityId?.message}
      >
        {(control) => (
          <Controller
            control={form.control}
            name="modalityId"
            render={({ field }) => (
              <Select
                items={
                  modalityList.data?.data.map((item) => ({
                    value: item.id,
                    label: item.attributes.name,
                  })) ?? []
                }
                value={field.value || null}
                onValueChange={(value) => {
                  field.onChange(value ?? "");
                  form.setValue("rulesetId", "");
                  form.setValue("versionId", "");
                }}
                disabled={!disciplineId}
              >
                <SelectTrigger
                  id={control.id}
                  aria-invalid={control["aria-invalid"]}
                  aria-describedby={control["aria-describedby"]}
                  className="w-full"
                >
                  <SelectValue placeholder="Selecciona una modalidad" />
                </SelectTrigger>
                <SelectContent>
                  {modalityList.data?.data.map((item) => (
                    <SelectItem key={item.id} value={item.id}>
                      {item.attributes.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        )}
      </FormField>

      <FormField
        label="Reglamento"
        hint={modalityId ? undefined : "Elige primero una modalidad."}
        error={form.formState.errors.rulesetId?.message}
      >
        {(control) => (
          <Controller
            control={form.control}
            name="rulesetId"
            render={({ field }) => (
              <Select
                items={rulesetOptions.map((item) => ({ value: item.id, label: item.name }))}
                value={field.value || null}
                onValueChange={(value) => {
                  field.onChange(value ?? "");
                  form.setValue("versionId", "");
                }}
                disabled={!modalityId}
              >
                <SelectTrigger
                  id={control.id}
                  aria-invalid={control["aria-invalid"]}
                  aria-describedby={control["aria-describedby"]}
                  className="w-full"
                >
                  <SelectValue placeholder="Selecciona un reglamento" />
                </SelectTrigger>
                <SelectContent>
                  {rulesetOptions.map((item) => (
                    <SelectItem key={item.id} value={item.id}>
                      {item.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        )}
      </FormField>

      <FormField
        label="Revisión publicada"
        hint="Solo se listan revisiones publicadas. Una revisión posterior no reinterpreta esta competición."
        error={form.formState.errors.versionId?.message}
      >
        {(control) => (
          <Controller
            control={form.control}
            name="versionId"
            render={({ field }) => (
              <Select
                items={versionOptions.map((item) => ({ value: item.id, label: item.name }))}
                value={field.value || null}
                onValueChange={(value) => field.onChange(value ?? "")}
                disabled={!rulesetId}
              >
                <SelectTrigger
                  id={control.id}
                  aria-invalid={control["aria-invalid"]}
                  aria-describedby={control["aria-describedby"]}
                  className="w-full"
                >
                  <SelectValue placeholder="Selecciona una revisión" />
                </SelectTrigger>
                <SelectContent>
                  {versionOptions.map((item) => (
                    <SelectItem key={item.id} value={item.id}>
                      {item.name}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            )}
          />
        )}
      </FormField>

      {rulesetId && versionOptions.length === 0 ? (
        <FormMessage>
          Este reglamento no tiene revisiones publicadas. Publica una en Registro → Reglamentos.
        </FormMessage>
      ) : null}

      <FormField
        label="Política (opcional)"
        hint="Objeto JSON con reglas específicas. Si lo dejas vacío se guarda {}."
        error={form.formState.errors.policy?.message}
      >
        <Textarea
          rows={3}
          placeholder='{"formato":"grupos + eliminación"}'
          className="font-mono text-xs"
          {...form.register("policy")}
        />
      </FormField>
    </FormSheet>
  );
}
