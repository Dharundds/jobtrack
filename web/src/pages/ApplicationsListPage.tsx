import { AlertCircle, CalendarClock } from "lucide-react";
import { Link, useSearchParams } from "react-router-dom";
import { useApplications } from "@/api/hooks";
import type { Application, ApplicationSortField, ApplicationStatus } from "@/api/types";
import { Badge } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { Skeleton } from "@/components/ui/Skeleton";
import { Button } from "@/components/ui/Button";
import { CleanupNotice } from "@/components/CleanupNotice";
import { useAppOutletContext } from "@/lib/layout-context";
import { formatDate, formatRelative } from "@/lib/dates";
import { STATUS_COLORS, STATUS_LABELS } from "@/lib/status";
import { GmailLink } from "@/components/GmailLink";
import { cn } from "@/lib/utils";

const SORT_FIELDS: ApplicationSortField[] = ["last_activity", "applied_at", "company", "role", "status"];
const SORT_LABELS: Record<ApplicationSortField, string> = {
  last_activity: "Last activity",
  applied_at: "Applied date",
  company: "Company",
  role: "Role",
  status: "Status",
};

// Dates default to newest first, text columns to A–Z.
function defaultDir(field: ApplicationSortField): "asc" | "desc" {
  return field === "company" || field === "role" || field === "status" ? "asc" : "desc";
}

const CHIP_ORDER: ApplicationStatus[] = ["applied", "replied", "interview", "offer", "rejected"];

function upcomingInterview(app: Application): boolean {
  return !!app.next_interview_at && new Date(app.next_interview_at).getTime() > Date.now();
}

function needsAttention(app: Application): boolean {
  if (app.status === "rejected") return false;
  return app.awaiting_my_reply || upcomingInterview(app);
}

function nextStep(app: Application): { text: string; urgent: boolean } {
  if (app.status === "rejected") return { text: "Closed", urgent: false };
  if (upcomingInterview(app)) return { text: `Interview ${formatDate(app.next_interview_at)}`, urgent: true };
  if (app.awaiting_my_reply) return { text: "Reply owed", urgent: true };
  if (app.ghosted) return { text: "No reply · follow up", urgent: false };
  if (app.status === "offer") return { text: "Review the offer", urgent: false };
  if (app.status === "interview") return { text: "Waiting on next round", urgent: false };
  const d = app.days_since_last_activity;
  return { text: d > 0 ? `Waiting to hear back · ${d}d` : "Waiting to hear back", urgent: false };
}

export function ApplicationsListPage() {
  const { searchQuery } = useAppOutletContext();
  const [params, setParams] = useSearchParams();
  const status = params.get("status") ?? "";

  const rawSort = params.get("sort") as ApplicationSortField | null;
  const sort: ApplicationSortField = rawSort && SORT_FIELDS.includes(rawSort) ? rawSort : "last_activity";
  const rawDir = params.get("dir");
  const dir: "asc" | "desc" = rawDir === "asc" || rawDir === "desc" ? rawDir : defaultDir(sort);

  const { data, isLoading, isError, refetch } = useApplications({
    q: searchQuery || undefined,
    sort,
    dir,
  });

  const all = data?.applications ?? [];
  const counts = all.reduce<Record<string, number>>((m, a) => {
    m[a.status] = (m[a.status] ?? 0) + 1;
    return m;
  }, {});
  const attention = all.filter(needsAttention);
  const ghostedCount = all.filter((a) => a.ghosted).length;
  const matches = (a: Application) => (status === "ghosted" ? a.ghosted : a.status === status);
  const apps = status ? all.filter(matches) : all;

  const setParam = (key: string, value: string) => {
    const next = new URLSearchParams(params);
    if (value) next.set(key, value);
    else next.delete(key);
    setParams(next);
  };

  const setSort = (field: ApplicationSortField, nextDir: "asc" | "desc") => {
    const next = new URLSearchParams(params);
    if (field === "last_activity" && nextDir === "desc") {
      next.delete("sort");
      next.delete("dir");
    } else {
      next.set("sort", field);
      next.set("dir", nextDir);
    }
    setParams(next);
  };

  const chip = (value: string, label: string, count: number) => {
    const active = status === value;
    return (
      <button
        key={value || "all"}
        type="button"
        onClick={() => setParam("status", value)}
        aria-pressed={active}
        className={cn(
          "inline-flex items-center gap-2 rounded-full border px-3 py-1.5 text-sm font-medium transition-colors",
          active
            ? "border-accent bg-accent text-accent-foreground dark:bg-accent/15 dark:text-accent"
            : "border-border bg-surface-elevated text-foreground-muted hover:text-foreground",
        )}
      >
        {label}
        <span className={cn("font-data text-xs", active ? "opacity-90" : "opacity-70")}>{count}</span>
      </button>
    );
  };

  return (
    <div className="space-y-6">
      <header className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="page-title">Applications</h1>
          <p className="page-lead">Everything in your pipeline, newest activity first.</p>
        </div>
        <div className="flex flex-wrap gap-2">
          <select
            value={sort}
            onChange={(e) => {
              const f = e.target.value as ApplicationSortField;
              setSort(f, defaultDir(f));
            }}
            className="h-9 rounded-md border border-border bg-surface-elevated px-2 text-sm"
            aria-label="Sort by"
          >
            {SORT_FIELDS.map((f) => (
              <option key={f} value={f}>
                Sort: {SORT_LABELS[f]}
              </option>
            ))}
          </select>
          <Button variant="secondary" size="sm" onClick={() => setSort(sort, dir === "asc" ? "desc" : "asc")}>
            {dir === "asc" ? "Oldest first" : "Newest first"}
          </Button>
        </div>
      </header>

      <CleanupNotice />

      {isLoading ? (
        <Skeleton className="h-64 w-full" />
      ) : isError ? (
        <EmptyState
          title="Could not load applications"
          description="Check that the backend is running and try again."
          actionLabel="Retry"
          onAction={() => refetch()}
        />
      ) : all.length === 0 ? (
        <EmptyState
          title="No applications yet"
          description="Connect Gmail and run Sync now to import job-related emails."
          actionLabel="Open settings"
          onAction={() => (window.location.href = "/settings")}
        />
      ) : (
        <>
          <div className="flex flex-wrap gap-2" role="group" aria-label="Filter by status">
            {chip("", "All", all.length)}
            {CHIP_ORDER.filter((s) => s !== "replied" || (counts[s] ?? 0) > 0).map((s) =>
              chip(s, STATUS_LABELS[s], counts[s] ?? 0),
            )}
            {chip("ghosted", "Ghosted", ghostedCount)}
          </div>

          {!status && attention.length > 0 ? (
            <section aria-labelledby="attention-title" className="panel p-4">
              <h2 id="attention-title" className="mb-3 flex items-center gap-2 text-sm font-semibold">
                <AlertCircle className="h-4 w-4 text-accent" aria-hidden />
                Needs attention
                <span className="font-data text-xs text-foreground-muted">{attention.length}</span>
              </h2>
              <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                {attention.slice(0, 6).map((app) => {
                  const step = nextStep(app);
                  return (
                    <li key={app.id}>
                      <Link
                        to={`/applications/${app.id}`}
                        className="flex items-center justify-between gap-3 rounded-md border border-border bg-surface px-3 py-2 hover:border-accent"
                      >
                        <span className="min-w-0">
                          <span className="block truncate text-sm font-medium">{app.company || "Unknown company"}</span>
                          <span className="block truncate text-xs text-foreground-muted">{app.role || "—"}</span>
                        </span>
                        <span className="flex shrink-0 items-center gap-1 text-xs font-medium text-accent">
                          {upcomingInterview(app) ? <CalendarClock className="h-3.5 w-3.5" aria-hidden /> : null}
                          {step.text}
                        </span>
                      </Link>
                    </li>
                  );
                })}
              </ul>
            </section>
          ) : null}

          {apps.length === 0 ? (
            <p className="py-8 text-center text-sm text-foreground-muted">Nothing with this status.</p>
          ) : (
            <div className="panel overflow-x-auto">
              <table className="w-full min-w-[640px] text-left text-sm">
                <thead className="border-b border-border bg-surface-muted font-data text-[11px] uppercase tracking-wide text-foreground-muted">
                  <tr>
                    <th className="px-4 py-3 font-medium">Company</th>
                    <th className="px-4 py-3 font-medium">Role</th>
                    <th className="px-4 py-3 font-medium">Status</th>
                    <th className="px-4 py-3 font-medium">Next step</th>
                    <th className="whitespace-nowrap px-4 py-3 font-medium">Last activity</th>
                  </tr>
                </thead>
                <tbody>
                  {apps.map((app) => {
                    const step = nextStep(app);
                    return (
                      <tr key={app.id} className="border-b border-border last:border-0 hover:bg-surface-muted/60">
                        <td className="px-4 py-3">
                          <div className="flex flex-wrap items-center gap-2">
                            <Link to={`/applications/${app.id}`} className="font-medium hover:text-accent">
                              {app.company || "Unknown company"}
                            </Link>
                            <GmailLink
                              threadId={app.thread_id}
                              className="text-foreground-muted no-underline hover:text-accent"
                              label={`Open ${app.company || "application"} in Gmail`}
                              showIcon
                            />
                          </div>
                        </td>
                        <td className="px-4 py-3 text-foreground-muted">{app.role || "—"}</td>
                        <td className="px-4 py-3">
                          <Badge className={cn(STATUS_COLORS[app.status])}>{STATUS_LABELS[app.status]}</Badge>
                        </td>
                        <td className={cn("whitespace-nowrap px-4 py-3", step.urgent ? "font-medium text-accent" : "text-foreground-muted")}>
                          {step.text}
                        </td>
                        <td className="whitespace-nowrap px-4 py-3 font-data text-foreground-muted">{formatRelative(app.last_activity_at)}</td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
    </div>
  );
}
