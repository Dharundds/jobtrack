import { useEffect, useMemo, useRef, useState } from "react";
import { Trash2 } from "lucide-react";
import { useCreateRule, useDeleteRule, usePatchRule, useRules } from "@/api/hooks";
import type { Rule } from "@/api/types";
import { Button } from "@/components/ui/Button";
import { EmptyState } from "@/components/ui/EmptyState";
import { Skeleton } from "@/components/ui/Skeleton";
import { useToast } from "@/components/ui/Toast";
import { cn } from "@/lib/utils";
import { SectionCard, inputClass } from "./fields";

const EVENT_TYPES = [
  "applied",
  "acknowledged",
  "rejected",
  "interview_invite",
  "assessment",
  "offer",
  "recruiter_outreach",
  "other",
] as const;

const PAGE = 40;

export function RulesSettings() {
  const { data, isLoading } = useRules();
  const createRule = useCreateRule();
  const patchRule = usePatchRule();
  const deleteRule = useDeleteRule();
  const { toast } = useToast();

  const [q, setQ] = useState("");
  const [event, setEvent] = useState("");
  const [shown, setShown] = useState(PAGE);
  const [adding, setAdding] = useState(false);
  const [field, setField] = useState<Rule["field"]>("subject");
  const [pattern, setPattern] = useState("");
  const [newEvent, setNewEvent] = useState<string>("applied");

  const rules = useMemo(() => data?.rules ?? [], [data]);
  const filtered = useMemo(() => {
    const needle = q.trim().toLowerCase();
    return rules.filter(
      (r) =>
        (!event || r.event_type === event) &&
        (!needle || r.pattern.toLowerCase().includes(needle) || r.field.includes(needle)),
    );
  }, [rules, q, event]);
  useEffect(() => setShown(PAGE), [q, event]);

  const eventsInUse = useMemo(() => Array.from(new Set(rules.map((r) => r.event_type))).sort(), [rules]);

  const add = () => {
    if (!pattern.trim()) {
      toast("Pattern is required", "error");
      return;
    }
    try {
      new RegExp(pattern.replace(/^\(\?i\)/, ""));
    } catch {
      toast("That is not a valid regular expression", "error");
      return;
    }
    createRule.mutate(
      { field, pattern: pattern.trim(), event_type: newEvent, enabled: true },
      {
        onSuccess: () => {
          toast("Rule added");
          setPattern("");
          setAdding(false);
        },
        onError: (e) => toast(e.message, "error"),
      },
    );
  };

  return (
    <SectionCard
      title="Classification rules"
      description={
        <>
          Regular expressions that label each email (applied, rejected, interview…). The LLM, when enabled, overrides
          these; rules are the fallback and the only classifier during sync. Prefix a pattern with{" "}
          <code className="font-data">(?i)</code> to ignore case.
        </>
      }
    >
      <div className="flex flex-wrap items-center gap-2">
        <input
          type="search"
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="Search patterns…"
          aria-label="Search rules"
          className={cn(inputClass, "mt-0 w-56")}
        />
        <select
          value={event}
          onChange={(e) => setEvent(e.target.value)}
          aria-label="Filter by event"
          className={cn(inputClass, "mt-0 w-44")}
        >
          <option value="">All events</option>
          {eventsInUse.map((e) => (
            <option key={e} value={e}>
              {e}
            </option>
          ))}
        </select>
        <span className="font-data text-xs text-foreground-muted">
          {filtered.length === rules.length ? `${rules.length} rules` : `${filtered.length} of ${rules.length}`}
        </span>
        <Button className="ml-auto" variant={adding ? "ghost" : "primary"} size="sm" onClick={() => setAdding((v) => !v)}>
          {adding ? "Cancel" : "Add rule"}
        </Button>
      </div>

      {adding && (
        <div className="space-y-3 rounded-md border border-border bg-surface-muted/40 p-3">
          <div className="flex flex-wrap gap-2">
            <select
              value={field}
              onChange={(e) => setField(e.target.value as Rule["field"])}
              aria-label="Match field"
              className={cn(inputClass, "mt-0 w-32")}
            >
              <option value="subject">subject</option>
              <option value="body">body</option>
              <option value="from">from</option>
            </select>
            <input
              value={pattern}
              onChange={(e) => setPattern(e.target.value)}
              placeholder="(?i)thank you for applying"
              aria-label="Regex pattern"
              spellCheck={false}
              className={cn(inputClass, "mt-0 min-w-[14rem] flex-1 font-mono")}
            />
            <select
              value={newEvent}
              onChange={(e) => setNewEvent(e.target.value)}
              aria-label="Event type"
              className={cn(inputClass, "mt-0 w-48")}
            >
              {EVENT_TYPES.map((e) => (
                <option key={e} value={e}>
                  {e}
                </option>
              ))}
            </select>
            <Button variant="primary" onClick={add} disabled={createRule.isPending}>
              Add
            </Button>
          </div>
          <p className="text-xs text-foreground-muted">New rules apply to mail classified from now on.</p>
        </div>
      )}

      {isLoading ? (
        <Skeleton className="h-40" />
      ) : rules.length === 0 ? (
        <EmptyState title="No rules" description="Add a rule to classify mail by pattern." />
      ) : filtered.length === 0 ? (
        <p className="py-6 text-center text-sm text-foreground-muted">No rules match this filter.</p>
      ) : (
        <>
          <ul className="divide-y divide-border rounded-md border border-border">
            {filtered.slice(0, shown).map((rule) => (
              <RuleRow
                key={rule.id}
                rule={rule}
                onToggle={(enabled) =>
                  patchRule.mutate({ id: rule.id, body: { enabled } }, { onError: (e) => toast(e.message, "error") })
                }
                onDelete={() =>
                  deleteRule.mutate(rule.id, {
                    onSuccess: () => toast("Rule deleted"),
                    onError: (e) => toast(e.message, "error"),
                  })
                }
              />
            ))}
          </ul>
          {filtered.length > shown && (
            <div className="text-center">
              <Button variant="ghost" size="sm" onClick={() => setShown((n) => n + PAGE)}>
                Show {Math.min(PAGE, filtered.length - shown)} more
              </Button>
            </div>
          )}
        </>
      )}
    </SectionCard>
  );
}

function RuleRow({
  rule,
  onToggle,
  onDelete,
}: {
  rule: Rule;
  onToggle: (enabled: boolean) => void;
  onDelete: () => void;
}) {
  const [confirming, setConfirming] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout>>();
  useEffect(() => () => clearTimeout(timer.current), []);

  return (
    <li className={cn("flex items-center gap-3 px-3 py-2", !rule.enabled && "opacity-55")}>
      <input
        type="checkbox"
        checked={rule.enabled}
        onChange={(e) => onToggle(e.target.checked)}
        aria-label={`Rule ${rule.id} enabled`}
        className="h-4 w-4 shrink-0 accent-[var(--accent,#b46212)]"
      />
      <span className="w-14 shrink-0 font-data text-xs uppercase text-foreground-muted">{rule.field}</span>
      <code className="min-w-0 flex-1 truncate font-data text-xs" title={rule.pattern}>
        {rule.pattern}
      </code>
      <span className="hidden shrink-0 rounded border border-border px-1.5 py-0.5 font-data text-[11px] sm:inline">
        {rule.event_type}
      </span>
      {confirming ? (
        <Button
          variant="danger"
          size="sm"
          onClick={() => {
            clearTimeout(timer.current);
            onDelete();
          }}
          onBlur={() => setConfirming(false)}
          autoFocus
        >
          Confirm delete
        </Button>
      ) : (
        <Button
          variant="ghost"
          size="sm"
          aria-label={`Delete rule ${rule.id}`}
          title="Delete rule"
          onClick={() => {
            setConfirming(true);
            timer.current = setTimeout(() => setConfirming(false), 4000);
          }}
        >
          <Trash2 className="h-3.5 w-3.5" aria-hidden />
        </Button>
      )}
    </li>
  );
}
