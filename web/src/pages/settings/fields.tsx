import type { ReactNode } from "react";
import { cn } from "@/lib/utils";

export const inputClass =
  "mt-1 h-9 w-full rounded-md border border-border bg-surface px-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent/40";

export function Field({
  label,
  hint,
  children,
  className,
}: {
  label: string;
  hint?: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <label className={cn("block text-sm font-medium text-foreground", className)}>
      {label}
      {children}
      {hint ? <span className="mt-1 block text-xs font-normal text-foreground-muted">{hint}</span> : null}
    </label>
  );
}

export function SectionCard({
  title,
  description,
  children,
}: {
  title: string;
  description?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section className="panel space-y-4 p-5">
      <header className="space-y-1">
        <h2 className="text-base font-semibold text-foreground">{title}</h2>
        {description ? <p className="text-sm text-foreground-muted">{description}</p> : null}
      </header>
      {children}
    </section>
  );
}

/** Footer for a section that saves on its own: shows state next to the buttons that act on it. */
export function SaveBar({ dirty, children }: { dirty: boolean; children: ReactNode }) {
  return (
    <div className="flex flex-wrap items-center gap-2 border-t border-border pt-4">
      {children}
      <span
        className={cn(
          "text-xs",
          dirty ? "text-amber-700 dark:text-amber-300" : "text-foreground-muted",
        )}
        role="status"
      >
        {dirty ? "Unsaved changes" : "All changes saved"}
      </span>
    </div>
  );
}
