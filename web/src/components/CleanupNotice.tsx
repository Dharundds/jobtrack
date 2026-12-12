import { Copy } from "lucide-react";
import { Link } from "react-router-dom";
import { useRegroupPreview, useSyncStatus } from "@/api/hooks";

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** Points the user at Settings when there are duplicates, unrelated mail or bad entries to clean up. */
export function CleanupNotice() {
  const { data: sync } = useSyncStatus();
  const busy = Boolean(sync?.running || sync?.llm_classify_running);
  const { data } = useRegroupPreview(!busy);

  const merges = data?.summary.merges ?? 0;
  const alerts = data?.summary.ignored ?? 0;
  const fixes = (data?.summary.renames ?? 0) + (data?.summary.reclassified ?? 0);
  if (busy || merges + alerts + fixes === 0) {
    return null;
  }

  const found = [
    merges > 0 ? plural(merges, "duplicate application", "duplicate applications") : "",
    alerts > 0 ? plural(alerts, "unrelated email", "unrelated emails") : "",
    fixes > 0 ? plural(fixes, "entry to fix", "entries to fix") : "",
  ]
    .filter(Boolean)
    .join(", ");

  return (
    <div
      role="status"
      className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-accent/30 bg-accent/10 px-4 py-3 text-sm"
    >
      <span className="flex items-center gap-2">
        <Copy className="h-4 w-4 shrink-0 text-accent" aria-hidden />
        Found {found} to clean up.
      </span>
      <Link to="/settings?tab=maintenance" className="font-semibold text-accent hover:underline">
        Review
      </Link>
    </div>
  );
}
