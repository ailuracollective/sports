import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { DataTable } from "@/components/app/data-table";
import {
  NamedResourceDialog,
  type NamedResourceInput,
} from "@/components/app/named-resource-dialog";
import { FormField } from "@/components/app/form-field";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/shadcn/card";
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/shadcn/dialog";
import { Input } from "@/components/shadcn/input";
import { Textarea } from "@/components/shadcn/textarea";
import { queryKeys } from "@/lib/api/queries";
import type { ModalityAttributes } from "@/lib/api/resources";
import { disciplines } from "@/lib/api/resources";

const modalitySchema = z.object({
  code: z
    .string()
    .min(2, "At least 2 characters")
    .max(64)
    .regex(/^[a-z][a-z0-9_-]*$/, "Lowercase letters, digits, _ or -"),
  name: z.string().min(1, "Enter a name").max(120),
  description: z.string().max(255).optional(),
});

type ModalityInput = z.infer<typeof modalitySchema>;

export const Route = createFileRoute("/_app/disciplines/$disciplineId")({
  component: DisciplineDetailPage,
});

function DisciplineDetailPage() {
  const { disciplineId } = Route.useParams();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState(false);
  const [creatingModality, setCreatingModality] = useState(false);

  const discipline = useQuery({
    queryKey: queryKeys.discipline(disciplineId),
    queryFn: () => disciplines.get(disciplineId),
  });
  const modalities = useQuery({
    queryKey: queryKeys.modalities(disciplineId),
    queryFn: () => disciplines.modalities(disciplineId),
  });

  const update = useMutation({
    mutationFn: (values: NamedResourceInput) => disciplines.update(disciplineId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: queryKeys.discipline(disciplineId),
      });
      await queryClient.invalidateQueries({ queryKey: queryKeys.disciplines });
      setEditing(false);
    },
  });

  const deactivate = useMutation({
    mutationFn: () => disciplines.deactivate(disciplineId),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.discipline(disciplineId) }),
  });

  if (discipline.isPending) return <Loading />;
  if (discipline.error) return <ErrorNotice error={discipline.error} />;

  const attributes = discipline.data.data.attributes;

  return (
    <div className="space-y-6">
      <PageHeader
        title={attributes.name}
        description={`${attributes.code} · ${attributes.source}`}
        actions={
          <>
            <Button variant="outline" size="sm" onClick={() => setEditing(true)}>
              Edit
            </Button>
            <Button
              variant="ghost"
              size="sm"
              disabled={!attributes.active || deactivate.isPending}
              onClick={() => {
                if (window.confirm("Deactivate this discipline?")) deactivate.mutate();
              }}
            >
              {attributes.active ? "Deactivate" : "Inactive"}
            </Button>
            <Link to="/disciplines" className="text-muted-foreground text-sm hover:underline">
              Back
            </Link>
          </>
        }
      />

      {deactivate.error ? <ErrorNotice error={deactivate.error} /> : null}

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Modalities</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex justify-end">
            <Button size="sm" onClick={() => setCreatingModality(true)}>
              New modality
            </Button>
          </div>

          {modalities.isPending ? <Loading /> : null}
          {modalities.error ? <ErrorNotice error={modalities.error} /> : null}

          {modalities.data ? (
            <DataTable<ModalityAttributes & { id: string }>
              rows={modalities.data.data.map((item) => ({
                ...item.attributes,
                id: item.id,
              }))}
              getKey={(row) => row.id}
              empty="This discipline has no modalities yet."
              columns={[
                {
                  header: "Name",
                  cell: (row) => (
                    <Link
                      to="/modalities/$modalityId"
                      params={{ modalityId: row.id }}
                      className="font-medium underline-offset-4 hover:underline"
                    >
                      {row.name}
                    </Link>
                  ),
                },
                {
                  header: "Code",
                  cell: (row) => <span className="font-mono text-xs">{row.code}</span>,
                },
                {
                  header: "State",
                  cell: (row) => (
                    <Badge variant={row.active ? "default" : "outline"}>
                      {row.active ? "active" : "inactive"}
                    </Badge>
                  ),
                },
              ]}
            />
          ) : null}
        </CardContent>
      </Card>

      <NamedResourceDialog
        open={editing}
        onOpenChange={setEditing}
        title="Edit discipline"
        initial={{ name: attributes.name, description: attributes.description }}
        submitLabel="Save discipline"
        isPending={update.isPending}
        error={update.error}
        onSubmit={(values) => update.mutate(values)}
      />

      <CreateModalityDialog
        open={creatingModality}
        onOpenChange={setCreatingModality}
        disciplineId={disciplineId}
        onCreated={() => {
          void queryClient.invalidateQueries({
            queryKey: queryKeys.modalities(disciplineId),
          });
          setCreatingModality(false);
        }}
      />
    </div>
  );
}

function CreateModalityDialog({
  open,
  onOpenChange,
  disciplineId,
  onCreated,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  disciplineId: string;
  onCreated: () => void;
}) {
  const form = useForm<ModalityInput>({
    resolver: zodResolver(modalitySchema),
    defaultValues: { code: "", name: "", description: "" },
  });

  const create = useMutation({
    mutationFn: (values: ModalityInput) => disciplines.createModality(disciplineId, values),
    onSuccess: () => {
      form.reset();
      onCreated();
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New modality</DialogTitle>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit((values) => create.mutate(values))}>
          <FormField
            label="Code"
            hint="Immutable and unique within the discipline."
            error={form.formState.errors.code?.message}
          >
            <Input placeholder="football-11" {...form.register("code")} />
          </FormField>
          <FormField label="Name" error={form.formState.errors.name?.message}>
            <Input placeholder="11-a-side" {...form.register("name")} />
          </FormField>
          <FormField label="Description" error={form.formState.errors.description?.message}>
            <Textarea rows={3} {...form.register("description")} />
          </FormField>

          {create.error ? <ErrorNotice error={create.error} /> : null}

          <DialogFooter>
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancel
            </Button>
            <Button type="submit" disabled={create.isPending}>
              {create.isPending ? "Creating…" : "Create modality"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
