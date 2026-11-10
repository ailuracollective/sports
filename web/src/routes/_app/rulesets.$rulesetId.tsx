import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useState } from "react";

import { CapabilityEditor } from "@/components/app/capability-editor";
import { DataTable } from "@/components/app/data-table";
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
import { queryKeys } from "@/lib/api/queries";
import type { CapabilityValue, RulesetVersionAttributes } from "@/lib/api/resources";
import { capabilities, rulesets } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/rulesets/$rulesetId")({
  component: RulesetDetailPage,
});

function RulesetDetailPage() {
  const { rulesetId } = Route.useParams();
  const queryClient = useQueryClient();
  const [creating, setCreating] = useState(false);
  const [values, setValues] = useState<CapabilityValue[]>([]);

  const ruleset = useQuery({
    queryKey: queryKeys.ruleset(rulesetId),
    queryFn: () => rulesets.get(rulesetId),
  });
  const versions = useQuery({
    queryKey: queryKeys.rulesetVersions(rulesetId),
    queryFn: () => rulesets.versions(rulesetId),
  });
  const catalog = useQuery({ queryKey: queryKeys.capabilities, queryFn: capabilities.list });

  const createVersion = useMutation({
    mutationFn: () => rulesets.createVersion(rulesetId, values),
    onSuccess: async () => {
      await queryClient.invalidateQueries({
        queryKey: queryKeys.rulesetVersions(rulesetId),
      });
      setValues([]);
      setCreating(false);
    },
  });

  if (ruleset.isPending) return <Loading />;
  if (ruleset.error) return <ErrorNotice error={ruleset.error} />;

  const attributes = ruleset.data.data.attributes;

  return (
    <div className="space-y-6">
      <PageHeader
        title={attributes.name}
        description={`${attributes.code} · ruleset ${rulesetId}`}
        actions={
          <Link to="/rulesets/new" className="text-muted-foreground text-sm hover:underline">
            New ruleset
          </Link>
        }
      />

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Revisions</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <div className="flex justify-end">
            <Button size="sm" onClick={() => setCreating(true)}>
              New revision
            </Button>
          </div>

          {versions.isPending ? <Loading /> : null}
          {versions.error ? <ErrorNotice error={versions.error} /> : null}

          {versions.data ? (
            <DataTable<RulesetVersionAttributes & { id: string }>
              rows={versions.data.data.map((item) => ({
                ...item.attributes,
                id: item.id,
              }))}
              getKey={(row) => row.id}
              empty="No revisions yet."
              columns={[
                {
                  header: "Revision",
                  cell: (row) => (
                    <Link
                      to="/rulesets/$rulesetId/versions/$versionId"
                      params={{ rulesetId, versionId: row.id }}
                      className="font-medium underline-offset-4 hover:underline"
                    >
                      #{row.revision}
                    </Link>
                  ),
                },
                {
                  header: "State",
                  cell: (row) => <Badge variant="secondary">{row.state}</Badge>,
                },
                {
                  header: "Capabilities",
                  cell: (row) => row.capabilities.length,
                },
                {
                  header: "Updated",
                  cell: (row) => new Date(row.updated_at).toLocaleString(),
                  className: "text-muted-foreground",
                },
              ]}
            />
          ) : null}
        </CardContent>
      </Card>

      <Dialog open={creating} onOpenChange={setCreating}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>New revision</DialogTitle>
          </DialogHeader>
          <CapabilityEditor
            catalog={catalog.data?.data ?? []}
            value={values}
            onChange={setValues}
          />
          {createVersion.error ? <ErrorNotice error={createVersion.error} /> : null}
          <DialogFooter>
            <Button variant="ghost" onClick={() => setCreating(false)}>
              Cancel
            </Button>
            <Button disabled={createVersion.isPending} onClick={() => createVersion.mutate()}>
              {createVersion.isPending ? "Creating…" : "Create revision"}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
