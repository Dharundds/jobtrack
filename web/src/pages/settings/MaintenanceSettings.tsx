import { useRegroupApplications } from "@/api/hooks";
import { Button } from "@/components/ui/Button";
import { useToast } from "@/components/ui/Toast";
import { SectionCard } from "./fields";

export function MaintenanceSettings() {
  const regroup = useRegroupApplications();
  const { toast } = useToast();
  const data = regroup.data;

  return (
    <SectionCard
      title="Clean up applications"
      description="Repairs existing rows after grouping fixes: moves interview invites that landed under the wrong company, merges duplicates of the same company into one application, detaches job alerts and unrelated mail, fixes garbled names and missed rejections, and removes applications left empty. Notes and manual status are kept."
    >
      <div className="flex flex-wrap items-center gap-2">
        <Button variant="secondary" disabled={regroup.isPending} onClick={() => regroup.mutate(true)}>
          {regroup.isPending && regroup.variables === true ? "Checking…" : "Preview changes"}
        </Button>
        {data?.dry_run && !data.empty && (
          <Button
            variant="primary"
            disabled={regroup.isPending}
            onClick={() =>
              regroup.mutate(false, {
                onSuccess: (r) =>
                  toast(
                    `Cleaned up: ${r.summary.merges} merged, ${r.summary.messages_moved} moved, ${r.summary.ignored} emails detached, ${r.summary.reclassified} statuses fixed, ${r.summary.deleted} removed`,
                  ),
                onError: (e) => toast(e.message, "error"),
              })
            }
          >
            Apply {data.lines.length} changes
          </Button>
        )}
        {!data && <span className="text-xs text-foreground-muted">Nothing changes until you apply.</span>}
      </div>
      {regroup.isError && <p className="text-sm text-status-rejected">{regroup.error.message}</p>}
      {data?.empty && (
        <p className="text-sm text-foreground-muted">
          {data.dry_run ? "Nothing to regroup: applications already look consistent." : "Done: nothing left to regroup."}
        </p>
      )}
      {data && !data.empty && (
        <ul className="max-h-72 space-y-1 overflow-y-auto rounded-md border border-border bg-surface p-2 font-data text-xs">
          {data.lines.map((l, i) => (
            <li key={i} className="flex gap-2">
              <span className="w-14 shrink-0 uppercase text-foreground-muted">{l.kind}</span>
              <span className="min-w-0 break-words">
                {l.text}
                {l.detail ? <span className="text-foreground-muted"> ({l.detail})</span> : null}
              </span>
            </li>
          ))}
        </ul>
      )}
    </SectionCard>
  );
}
