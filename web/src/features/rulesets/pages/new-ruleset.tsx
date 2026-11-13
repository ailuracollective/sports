import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { ErrorNotice, PageHeader } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { Card, CardContent } from "@/components/shadcn/card";
import { Input } from "@/components/shadcn/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/shadcn/select";
import { Spinner } from "@/components/shadcn/spinner";
import { Textarea } from "@/components/shadcn/textarea";
import { disciplines } from "@/features/disciplines/api";
import { disciplineKeys } from "@/features/disciplines/queries";
import { rulesets } from "../api";
import { rulesetKeys } from "../queries";

const schema = z.object({
  code: z
    .string()
    .min(2, "Mínimo 2 caracteres")
    .max(64)
    .regex(/^[a-z][a-z0-9_-]*$/, "Minúsculas, dígitos, _ o -"),
  name: z.string().min(1, "Introduce un nombre").max(120),
  description: z.string().max(255).optional(),
});

type CreateInput = z.infer<typeof schema>;

export function NewRulesetPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [disciplineId, setDisciplineId] = useState("");
  const [modalityId, setModalityId] = useState("");

  const disciplineList = useQuery({
    queryKey: disciplineKeys.catalog,
    queryFn: disciplines.all,
  });
  const modalityList = useQuery({
    queryKey: disciplineKeys.allModalities(disciplineId),
    queryFn: () => disciplines.allModalities(disciplineId),
    enabled: disciplineId !== "",
  });

  const form = useForm<CreateInput>({
    resolver: zodResolver(schema),
    defaultValues: { code: "", name: "", description: "" },
  });

  const create = useMutation({
    mutationFn: (values: CreateInput) => rulesets.create({ ...values, modalityId }),
    onSuccess: async (document) => {
      await queryClient.invalidateQueries({ queryKey: rulesetKeys.all });
      await navigate({
        to: "/rulesets/$rulesetId",
        params: { rulesetId: document.data.id },
      });
    },
  });

  const noModalities = disciplineId !== "" && modalityList.data?.data.length === 0;
  const disciplineItems =
    disciplineList.data?.data.map((item) => ({
      value: item.id,
      label: `${item.attributes.name} (${item.attributes.code})`,
    })) ?? [];
  const modalityItems =
    modalityList.data?.data.map((item) => ({
      value: item.id,
      label: `${item.attributes.name} (${item.attributes.code})`,
    })) ?? [];

  return (
    <div className="space-y-6">
      <PageHeader
        title="Nuevo reglamento"
        description="Un reglamento pertenece a una modalidad y contiene sus revisiones."
      />

      <Card>
        <CardContent>
          <form
            className="max-w-md space-y-4"
            onSubmit={form.handleSubmit((values) => create.mutate(values))}
          >
            <FormField
              label="Disciplina"
              hint="Los reglamentos pertenecen a una modalidad, y las modalidades a una disciplina."
            >
              {(control) => (
                <Select
                  items={disciplineItems}
                  value={disciplineId || null}
                  onValueChange={(value) => {
                    setDisciplineId(value ?? "");
                    setModalityId("");
                  }}
                >
                  <SelectTrigger className="w-full" {...control}>
                    <SelectValue placeholder="Selecciona una disciplina" />
                  </SelectTrigger>
                  <SelectContent>
                    {disciplineItems.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            </FormField>

            <FormField
              label="Modalidad"
              hint={noModalities ? "Esta disciplina todavía no tiene modalidades." : undefined}
            >
              {(control) => (
                <Select
                  items={modalityItems}
                  value={modalityId || null}
                  disabled={!disciplineId}
                  onValueChange={(value) => setModalityId(value ?? "")}
                >
                  <SelectTrigger className="w-full" {...control}>
                    <SelectValue placeholder="Selecciona una modalidad" />
                  </SelectTrigger>
                  <SelectContent>
                    {modalityItems.map((item) => (
                      <SelectItem key={item.value} value={item.value}>
                        {item.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              )}
            </FormField>

            {noModalities ? (
              <Link
                to="/disciplines/$disciplineId"
                params={{ disciplineId }}
                className="text-sm underline underline-offset-4"
              >
                Abre la disciplina y añade una modalidad
              </Link>
            ) : null}

            <FormField
              label="Código"
              hint="Inmutable y único dentro de la modalidad."
              error={form.formState.errors.code?.message}
            >
              <Input placeholder="fifa-2026" {...form.register("code")} />
            </FormField>
            <FormField label="Nombre" error={form.formState.errors.name?.message}>
              <Input placeholder="FIFA 2026" {...form.register("name")} />
            </FormField>
            <FormField label="Descripción" error={form.formState.errors.description?.message}>
              <Textarea rows={3} {...form.register("description")} />
            </FormField>

            {create.error ? <ErrorNotice error={create.error} /> : null}

            <div className="space-y-1">
              <Button type="submit" disabled={create.isPending || modalityId === ""}>
                {create.isPending ? <Spinner /> : null}
                Crear reglamento
              </Button>
              {modalityId === "" ? (
                <p className="text-muted-foreground text-xs">
                  Elige primero una disciplina y una modalidad.
                </p>
              ) : null}
            </div>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
