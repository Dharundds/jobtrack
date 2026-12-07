import { useEffect, useState } from "react";
import { usePatchSettings, useTriggerSync } from "@/api/hooks";
import type { Settings } from "@/api/types";
import { Button } from "@/components/ui/Button";
import { useToast } from "@/components/ui/Toast";
import { cn } from "@/lib/utils";
import { Field, SaveBar, SectionCard, inputClass } from "./fields";

export function SyncSettings({
  settings,
  onDirtyChange,
}: {
  settings: Settings;
  onDirtyChange: (dirty: boolean) => void;
}) {
  const patch = usePatchSettings();
  const sync = useTriggerSync();
  const { toast } = useToast();
  const [query, setQuery] = useState("");
  const [minutes, setMinutes] = useState(30);

  useEffect(() => {
    setQuery(settings.gmail_query);
    setMinutes(settings.sync_interval_minutes);
  }, [settings]);

  const dirty = query !== settings.gmail_query || minutes !== settings.sync_interval_minutes;
  useEffect(() => onDirtyChange(dirty), [dirty, onDirtyChange]);

  return (
    <div className="space-y-6">
      <SectionCard
        title="Gmail sync"
        description="Which mail is pulled in, and how often the background sync runs."
      >
        <Field
          label="Gmail search query"
          hint="Same syntax as the Gmail search box. Only matching mail is imported."
        >
          <textarea
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            rows={4}
            spellCheck={false}
            className={cn(inputClass, "h-auto py-2 font-mono leading-snug")}
            placeholder="e.g. newer_than:90d (subject:application OR ...)"
          />
        </Field>
        <Field
          label="Sync every (minutes)"
          hint="Saved here; the running worker uses the interval from the time it started, so restart to apply."
        >
          <input
            type="number"
            min={5}
            max={1440}
            value={minutes}
            onChange={(e) => setMinutes(Number(e.target.value))}
            className={cn(inputClass, "w-28")}
          />
        </Field>
        <SaveBar dirty={dirty}>
          <Button
            variant="primary"
            disabled={patch.isPending || !dirty}
            onClick={() =>
              patch.mutate(
                { gmail_query: query, sync_interval_minutes: minutes },
                {
                  onSuccess: () => toast("Sync settings saved"),
                  onError: (e) => toast(e.message, "error"),
                },
              )
            }
          >
            Save sync settings
          </Button>
        </SaveBar>
      </SectionCard>

      <SectionCard
        title="Full rescan"
        description="Incremental sync only fetches new mail. After changing the query above, run a full rescan so older matching mail is listed again. It can take a while on large mailboxes."
      >
        <div>
          <Button
            variant="secondary"
            disabled={sync.isPending || dirty}
            title={dirty ? "Save your sync settings first so the rescan uses them" : undefined}
            onClick={() =>
              sync.mutate(
                { full: true },
                {
                  onSuccess: (res) =>
                    res.message === "sync already running"
                      ? toast("Sync already running", "error")
                      : toast("Full mailbox rescan started"),
                  onError: (e) => toast(e.message, "error"),
                },
              )
            }
          >
            Run full rescan
          </Button>
          {dirty && <p className="mt-2 text-xs text-foreground-muted">Save your sync settings first.</p>}
        </div>
      </SectionCard>
    </div>
  );
}
