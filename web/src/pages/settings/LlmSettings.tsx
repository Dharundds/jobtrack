import { useEffect, useMemo, useState } from "react";
import { usePatchSettings, useTestLLM } from "@/api/hooks";
import type { Settings } from "@/api/types";
import { Button } from "@/components/ui/Button";
import { useToast } from "@/components/ui/Toast";
import { cn } from "@/lib/utils";
import { Field, SaveBar, SectionCard, inputClass } from "./fields";

const PRESETS = [
  { id: "lmstudio", label: "LM Studio (local)", baseURL: "http://localhost:1234/v1", model: "" },
  {
    id: "nvidia",
    label: "NVIDIA API",
    baseURL: "https://integrate.api.nvidia.com/v1",
    model: "mistralai/mistral-large-4-1t-a52b",
  },
] as const;

const normURL = (u: string) => {
  const t = u.trim().replace(/\/+$/, "");
  return t === "" || t.endsWith("/v1") ? t : `${t}/v1`;
};

function isCloud(url: string): boolean {
  try {
    const host = new URL(url.trim()).hostname;
    return host !== "" && !["localhost", "127.0.0.1", "[::1]"].includes(host) && !host.endsWith(".local");
  } catch {
    return false;
  }
}

export function LlmSettings({
  settings,
  onDirtyChange,
}: {
  settings: Settings;
  onDirtyChange: (dirty: boolean) => void;
}) {
  const patch = usePatchSettings();
  const test = useTestLLM();
  const { toast } = useToast();

  const [baseURL, setBaseURL] = useState("");
  const [model, setModel] = useState("");
  const [apiKey, setApiKey] = useState("");
  const [concurrency, setConcurrency] = useState(2);

  useEffect(() => {
    setBaseURL(settings.llm_base_url ?? "");
    setModel(settings.llm_model ?? "");
    setConcurrency(settings.llm_concurrency ?? 2);
    setApiKey("");
  }, [settings]);

  const dirty =
    normURL(baseURL) !== normURL(settings.llm_base_url ?? "") ||
    model.trim() !== (settings.llm_model ?? "").trim() ||
    apiKey.trim() !== "" ||
    concurrency !== (settings.llm_concurrency ?? 2);
  useEffect(() => onDirtyChange(dirty), [dirty, onDirtyChange]);

  const activePreset = useMemo(
    () => PRESETS.find((p) => normURL(p.baseURL) === normURL(baseURL))?.id,
    [baseURL],
  );
  const configured = !!(settings.llm_base_url && settings.llm_model);
  const cloud = isCloud(baseURL);

  const save = () =>
    patch.mutate(
      {
        llm_base_url: baseURL,
        llm_model: model,
        llm_concurrency: concurrency,
        ...(apiKey.trim() !== "" ? { llm_api_key: apiKey } : {}),
      },
      {
        onSuccess: () => toast("LLM settings saved"),
        onError: (e) => toast(e.message, "error"),
      },
    );

  const runTest = () =>
    test.mutate(
      { base_url: baseURL, model, api_key: apiKey.trim() || undefined },
      {
        onSuccess: (r) =>
          toast(
            r.ok
              ? "Works: the server accepted the key and model"
              : r.reachable
                ? `Server reachable, but the request failed: ${r.error ?? "unknown error"}`
                : `Server not reachable${r.error ? `: ${r.error}` : ""}`,
            r.ok ? "success" : "error",
          ),
        onError: (e) => toast(e.message, "error"),
      },
    );

  return (
    <SectionCard
      title="LLM classification"
      description={
        configured ? (
          <>
            Saved setup: <span className="font-data text-foreground">{settings.llm_model}</span> at{" "}
            <span className="font-data text-foreground">{settings.llm_base_url}</span>. Sync classifies with rules only;
            use the LLM button in the top bar to re-review applications.
          </>
        ) : (
          "Not set up yet. Without it, mail is classified by rules only. Pick a provider below, then save."
        )
      }
    >
      <div className="space-y-2">
        <p className="text-sm font-medium text-foreground">Provider</p>
        <div className="flex flex-wrap gap-2" role="group" aria-label="Provider preset">
          {PRESETS.map((p) => (
            <Button
              key={p.id}
              variant={activePreset === p.id ? "primary" : "secondary"}
              size="sm"
              aria-pressed={activePreset === p.id}
              onClick={() => {
                setBaseURL(p.baseURL);
                if (p.model && !model.trim()) setModel(p.model);
                else if (p.model && activePreset !== p.id) setModel(p.model);
              }}
            >
              {p.label}
            </Button>
          ))}
          <span className={cn("self-center text-xs text-foreground-muted", activePreset && "hidden")}>
            Custom OpenAI-compatible server
          </span>
        </div>
        <p className="text-xs text-foreground-muted">
          A preset only fills the fields below. Nothing is used until you save.
        </p>
      </div>

      {cloud && (
        <p className="rounded-md border border-amber-500/30 bg-amber-500/10 px-3 py-2 text-xs text-amber-800 dark:text-amber-200">
          Cloud provider: email excerpts (subject, sender, body text) are sent to it for classification. Use a local
          model if that is not acceptable.
        </p>
      )}

      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Base URL" className="sm:col-span-2">
          <input
            value={baseURL}
            onChange={(e) => setBaseURL(e.target.value)}
            className={cn(inputClass, "font-mono")}
            placeholder="http://localhost:1234/v1"
            spellCheck={false}
          />
        </Field>
        <Field label="Model" className="sm:col-span-2" hint="Exact model id as the provider lists it.">
          <input
            value={model}
            onChange={(e) => setModel(e.target.value)}
            className={cn(inputClass, "font-mono")}
            placeholder="e.g. qwen3.5-9b or mistralai/mistral-large-4-1t-a52b"
            spellCheck={false}
          />
        </Field>
        <Field
          label="API key"
          hint={
            settings.llm_api_key_set
              ? "A key is saved. Leave blank to keep it; type to replace it."
              : "Optional for local servers."
          }
        >
          <input
            type="password"
            value={apiKey}
            onChange={(e) => setApiKey(e.target.value)}
            autoComplete="off"
            className={cn(inputClass, "font-mono")}
            placeholder={settings.llm_api_key_set ? "••••••••" : "optional"}
          />
        </Field>
        <Field label="Parallel requests" hint="1–8. Lower it if the provider rate-limits you.">
          <input
            type="number"
            min={1}
            max={8}
            value={concurrency}
            onChange={(e) => setConcurrency(Number(e.target.value))}
            className={cn(inputClass, "w-24")}
          />
        </Field>
      </div>

      <SaveBar dirty={dirty}>
        <Button variant="primary" onClick={save} disabled={patch.isPending || !dirty}>
          Save LLM settings
        </Button>
        <Button variant="secondary" onClick={runTest} disabled={test.isPending || !baseURL.trim() || !model.trim()}>
          {test.isPending ? "Testing…" : dirty ? "Test these values" : "Test connection"}
        </Button>
      </SaveBar>
    </SectionCard>
  );
}
