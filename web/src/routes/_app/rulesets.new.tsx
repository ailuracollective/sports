import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery } from "@tanstack/react-query";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { FormField } from "@/components/app/form-field";
import { ErrorNotice, PageHeader } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import { Card, CardContent } from "@/components/shadcn/card";
import { Input } from "@/components/shadcn/input";
import { Textarea } from "@/components/shadcn/textarea";
import { queryKeys } from "@/lib/api/queries";
import { disciplines, rulesets } from "@/lib/api/resources";

const schema = z.object({
  code: z
    .string()
    .min(2, "At least 2 characters")
    .max(64)
    .regex(/^[a-z][a-z0-9_-]*$/, "Lowercase letters, digits, _ or -"),
  name: z.string().min(1, "Enter a name").max(120),
  description: z.string().max(255).optional(),
});

type CreateInput = z.infer<typeof schema>;

export const Route = createFileRoute("/_app/rulesets/new")({
  component: NewRulesetPage,
});

function NewRulesetPage() {
  const navigate = useNavigate();
  const [disciplineId, setDisciplineId] = useState("");
  const [modalityId, setModalityId] = useState("");

  const disciplineList = useQuery({
    queryKey: queryKeys.disciplines,
    queryFn: disciplines.list,
  });
  const modalityList = useQuery({
    queryKey: queryKeys.modalities(disciplineId),
    queryFn: () => disciplines.modalities(disciplineId),
    enabled: disciplineId !== "",
  });

  const form = useForm<CreateInput>({
    resolver: zodResolver(schema),
    defaultValues: { code: "", name: "", description: "" },
  });

  const create = useMutation({
    mutationFn: (values: CreateInput) => rulesets.create({ ...values, modalityId }),
    onSuccess: async (document) => {
      await navigate({
        to: "/rulesets/$rulesetId",
        params: { rulesetId: document.data.id },
      });
    },
  });

  return (
    <div className="space-y-6">
      <PageHeader
        title="New ruleset"
        description="A ruleset belongs to one modality and holds its revisions."
      />

      <Card>
        <CardContent className="pt-6">
          <form
            className="max-w-md space-y-4"
            onSubmit={form.handleSubmit((values) => create.mutate(values))}
          >
            <FormField label="Discipline">
              <select
                className="border-input h-8 w-full rounded-2xl border bg-transparent px-2 text-sm"
                value={disciplineId}
                onChange={(event) => {
                  setDisciplineId(event.target.value);
                  setModalityId("");
                }}
              >
                <option value="">Select a discipline</option>
                {disciplineList.data?.data.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.attributes.name} ({item.attributes.code})
                  </option>
                ))}
              </select>
            </FormField>

            <FormField label="Modality">
              <select
                className="border-input h-8 w-full rounded-2xl border bg-transparent px-2 text-sm"
                value={modalityId}
                disabled={!disciplineId}
                onChange={(event) => setModalityId(event.target.value)}
              >
                <option value="">Select a modality</option>
                {modalityList.data?.data.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.attributes.name} ({item.attributes.code})
                  </option>
                ))}
              </select>
            </FormField>

            <FormField
              label="Code"
              hint="Immutable and unique within the modality."
              error={form.formState.errors.code?.message}
            >
              <Input placeholder="fifa-2026" {...form.register("code")} />
            </FormField>
            <FormField label="Name" error={form.formState.errors.name?.message}>
              <Input placeholder="FIFA 2026" {...form.register("name")} />
            </FormField>
            <FormField label="Description" error={form.formState.errors.description?.message}>
              <Textarea rows={3} {...form.register("description")} />
            </FormField>

            {create.error ? <ErrorNotice error={create.error} /> : null}

            <Button type="submit" disabled={create.isPending || modalityId === ""}>
              {create.isPending ? "Creating…" : "Create ruleset"}
            </Button>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
