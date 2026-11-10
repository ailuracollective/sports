import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";

import { DataTable } from "@/components/app/data-table";
import { FormField } from "@/components/app/form-field";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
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
import type { DisciplineAttributes } from "@/lib/api/resources";
import { disciplines } from "@/lib/api/resources";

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

export const Route = createFileRoute("/_app/disciplines/")({
  component: DisciplinesPage,
});

function DisciplinesPage() {
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const list = useQuery({
    queryKey: queryKeys.disciplines,
    queryFn: disciplines.list,
  });

  return (
    <div className="space-y-4">
      <PageHeader
        title="Disciplines"
        description="Catalog entries; the code is immutable."
        actions={<Button onClick={() => setCreating(true)}>New discipline</Button>}
      />

      {list.isPending ? <Loading /> : null}
      {list.error ? <ErrorNotice error={list.error} /> : null}

      {list.data ? (
        <DataTable<DisciplineAttributes & { id: string }>
          rows={list.data.data.map((item) => ({ ...item.attributes, id: item.id }))}
          getKey={(row) => row.id}
          empty="No disciplines yet."
          columns={[
            {
              header: "Name",
              cell: (row) => (
                <Link
                  to="/disciplines/$disciplineId"
                  params={{ disciplineId: row.id }}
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
            { header: "Source", cell: (row) => <Badge variant="secondary">{row.source}</Badge> },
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

      <CreateDisciplineDialog
        open={creating}
        onOpenChange={setCreating}
        onCreated={() => {
          void queryClient.invalidateQueries({ queryKey: queryKeys.disciplines });
          setCreating(false);
        }}
      />
    </div>
  );
}

function CreateDisciplineDialog({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onCreated: () => void;
}) {
  const form = useForm<CreateInput>({
    resolver: zodResolver(schema),
    defaultValues: { code: "", name: "", description: "" },
  });

  const create = useMutation({
    mutationFn: (values: CreateInput) => disciplines.create(values),
    onSuccess: () => {
      form.reset();
      onCreated();
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>New discipline</DialogTitle>
        </DialogHeader>
        <form className="space-y-4" onSubmit={form.handleSubmit((values) => create.mutate(values))}>
          <FormField
            label="Code"
            hint="Immutable and unique."
            error={form.formState.errors.code?.message}
          >
            <Input placeholder="football" {...form.register("code")} />
          </FormField>
          <FormField label="Name" error={form.formState.errors.name?.message}>
            <Input placeholder="Football" {...form.register("name")} />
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
              {create.isPending ? "Creating…" : "Create discipline"}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
