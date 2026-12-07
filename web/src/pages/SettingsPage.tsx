import { useCallback, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { useSettings } from "@/api/hooks";
import { Skeleton } from "@/components/ui/Skeleton";
import { cn } from "@/lib/utils";
import { LlmSettings } from "./settings/LlmSettings";
import { MaintenanceSettings } from "./settings/MaintenanceSettings";
import { RulesSettings } from "./settings/RulesSettings";
import { SyncSettings } from "./settings/SyncSettings";

const TABS = [
  { id: "llm", label: "LLM" },
  { id: "sync", label: "Gmail sync" },
  { id: "rules", label: "Rules" },
  { id: "maintenance", label: "Maintenance" },
] as const;
type TabId = (typeof TABS)[number]["id"];

export function SettingsPage() {
  const [params, setParams] = useSearchParams();
  const requested = params.get("tab");
  const tab: TabId = TABS.some((t) => t.id === requested) ? (requested as TabId) : "llm";
  const { data: settings, isLoading } = useSettings();
  const [dirty, setDirty] = useState<Record<string, boolean>>({});
  const setLlmDirty = useCallback((v: boolean) => setDirty((d) => (d.llm === v ? d : { ...d, llm: v })), []);
  const setSyncDirty = useCallback((v: boolean) => setDirty((d) => (d.sync === v ? d : { ...d, sync: v })), []);

  const select = (id: TabId) => {
    const next = new URLSearchParams(params);
    if (id === "llm") next.delete("tab");
    else next.set("tab", id);
    setParams(next, { replace: true });
  };

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <header className="space-y-1">
        <h1 className="page-title">Settings</h1>
        <p className="page-lead">LLM provider, Gmail sync, classification rules and cleanup tools.</p>
      </header>

      <div role="tablist" aria-label="Settings sections" className="flex gap-1 border-b border-border">
        {TABS.map((t) => (
          <button
            key={t.id}
            role="tab"
            id={`tab-${t.id}`}
            aria-selected={tab === t.id}
            aria-controls={`panel-${t.id}`}
            type="button"
            onClick={() => select(t.id)}
            className={cn(
              "-mb-px inline-flex items-center gap-1.5 border-b-2 px-3 py-2 text-sm font-medium transition-colors",
              "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/40",
              tab === t.id
                ? "border-accent text-foreground"
                : "border-transparent text-foreground-muted hover:text-foreground",
            )}
          >
            {t.label}
            {dirty[t.id] && (
              <span className="h-1.5 w-1.5 rounded-full bg-amber-500" aria-label="unsaved changes" title="Unsaved changes" />
            )}
          </button>
        ))}
      </div>

      {/* All panels stay mounted so drafts survive switching tabs. */}
      <div role="tabpanel" id="panel-llm" aria-labelledby="tab-llm" hidden={tab !== "llm"}>
        {isLoading || !settings ? <Skeleton className="h-72" /> : <LlmSettings settings={settings} onDirtyChange={setLlmDirty} />}
      </div>
      <div role="tabpanel" id="panel-sync" aria-labelledby="tab-sync" hidden={tab !== "sync"}>
        {isLoading || !settings ? <Skeleton className="h-72" /> : <SyncSettings settings={settings} onDirtyChange={setSyncDirty} />}
      </div>
      <div role="tabpanel" id="panel-rules" aria-labelledby="tab-rules" hidden={tab !== "rules"}>
        <RulesSettings />
      </div>
      <div role="tabpanel" id="panel-maintenance" aria-labelledby="tab-maintenance" hidden={tab !== "maintenance"}>
        <MaintenanceSettings />
      </div>
    </div>
  );
}
