import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { CapabilityEditor } from "@/components/app/capability-editor";
import { DataTable } from "@/components/app/data-table";
import { ErrorNotice, Loading, PageHeader } from "@/components/app/page";
import { Badge } from "@/components/shadcn/badge";
import { Button } from "@/components/shadcn/button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/shadcn/card";
import { queryKeys } from "@/lib/api/queries";
import type { CapabilityValue, RulesetTransitionAttributes } from "@/lib/api/resources";
import { capabilities, rulesetVersions } from "@/lib/api/resources";

export const Route = createFileRoute("/_app/rulesets/$rulesetId/versions/$versionId")({
  component: RulesetVersionPage,
});

function RulesetVersionPage() {
  const { rulesetId, versionId } = Route.useParams();
  const queryClient = useQueryClient();
  const [values, setValues] = useState<CapabilityValue[]>([]);

  const version = useQuery({
    queryKey: queryKeys.rulesetVersion(versionId),
    queryFn: () => rulesetVersions.get(versionId),
  });
  const catalog = useQuery({ queryKey: queryKeys.capabilities, queryFn: capabilities.list });
  const transitions = useQuery({
    queryKey: queryKeys.rulesetTransitions(versionId),
    queryFn: () => rulesetVersions.transitions(versionId),
  });

  const loaded = version.data?.data.attributes;
  useEffect(() => {
    if (loaded) setValues(loaded.capabilities);
  }, [loaded]);

  const invalidate = async () => {
    await queryClient.invalidateQueries({ queryKey: queryKeys.rulesetVersion(versionId) });
    await queryClient.invalidateQueries({
      queryKey: queryKeys.rulesetTransitions(versionId),
    });
    await queryClient.invalidateQueries({ queryKey: queryKeys.rulesetVersions(rulesetId) });
  };

  const save = useMutation({
    mutationFn: () =>
      rulesetVersions.update(versionId, version.data?.data.attributes.version ?? 1, values),
    onSuccess: invalidate,
  });

  const action = useMutation({
    mutationFn: (run: () => Promise<unknown>) => run(),
    onSuccess: invalidate,
  });

  if (version.isPending) return <Loading />;
  if (version.error) return <ErrorNotice error={version.error} />;

  const attributes = version.data.data.attributes;
  const editable = attributes.state === "draft";

  return (
    <div className="space-y-6">
      <PageHeader
        title={`Revision #${attributes.revision}`}
        description={`Version ${attributes.version} · ruleset ${rulesetId}`}
        actions={
          <>
            <Badge variant="secondary">{attributes.state}</Badge>
            <Link
              to="/rulesets/$rulesetId"
              params={{ rulesetId }}
              className="text-muted-foreground text-sm hover:underline"
            >
              Back
            </Link>
          </>
        }
      />

      {save.error ? <ErrorNotice error={save.error} /> : null}
      {action.error ? <ErrorNotice error={action.error} /> : null}

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Capabilities</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <CapabilityEditor
            catalog={catalog.data?.data ?? []}
            value={values}
            onChange={setValues}
            disabled={!editable}
          />

          {editable ? (
            <Button disabled={save.isPending} onClick={() => save.mutate()}>
              {save.isPending ? "Saving…" : "Save capabilities"}
            </Button>
          ) : (
            <p className="text-muted-foreground text-sm">
              Published revisions are read-only history.
            </p>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Lifecycle</CardTitle>
        </CardHeader>
        <CardContent className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={action.isPending || attributes.state !== "draft"}
            onClick={() => action.mutate(() => rulesetVersions.validate(versionId))}
          >
            Validate
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={action.isPending || attributes.state !== "validated"}
            onClick={() => action.mutate(() => rulesetVersions.publish(versionId))}
          >
            Publish
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={action.isPending || attributes.state !== "validated"}
            onClick={() => action.mutate(() => rulesetVersions.returnToDraft(versionId))}
          >
            Return to draft
          </Button>
          <Button
            variant="ghost"
            size="sm"
            disabled={action.isPending || attributes.state !== "published"}
            onClick={() => {
              if (window.confirm("Supersede this published revision?")) {
                action.mutate(() => rulesetVersions.supersede(versionId));
              }
            }}
          >
            Supersede
          </Button>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Transitions</CardTitle>
        </CardHeader>
        <CardContent>
          {transitions.isPending ? <Loading /> : null}
          {transitions.error ? <ErrorNotice error={transitions.error} /> : null}
          {transitions.data ? (
            <DataTable<RulesetTransitionAttributes & { id: string }>
              rows={transitions.data.data.map((item) => ({
                ...item.attributes,
                id: item.id,
              }))}
              getKey={(row) => row.id}
              empty="No transitions yet."
              columns={[
                {
                  header: "Event",
                  cell: (row) => <span className="font-mono text-xs">{row.event}</span>,
                },
                {
                  header: "From → to",
                  cell: (row) => `${row.from_state} → ${row.to_state}`,
                },
                { header: "Actor", cell: (row) => row.actor, className: "font-mono text-xs" },
                {
                  header: "When",
                  cell: (row) => new Date(row.created_at).toLocaleString(),
                  className: "text-muted-foreground",
                },
              ]}
            />
          ) : null}
        </CardContent>
      </Card>
    </div>
  );
}
