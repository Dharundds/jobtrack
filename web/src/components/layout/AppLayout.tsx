import { useState } from "react";
import { Outlet } from "react-router-dom";
import { MobileNav, Sidebar } from "@/components/layout/Nav";
import { useAuthStatus } from "@/api/hooks";
import { TopBar } from "@/components/layout/TopBar";

export function AppLayout() {
  const { data: auth } = useAuthStatus();
  const [searchQuery, setSearchQuery] = useState("");

  return (
    <div className="flex min-h-screen bg-surface">
      <Sidebar />
      <div className="flex min-h-screen min-w-0 flex-1 flex-col pb-16 md:pb-0">
        <TopBar searchQuery={searchQuery} onSearchChange={setSearchQuery} />
        {auth?.demo ? (
          <div className="border-b border-border bg-accent/10 px-4 py-2 text-center text-xs text-foreground-muted md:px-8">
            You are viewing <strong className="font-semibold text-foreground">fictional demo data</strong>. Gmail sync and LLM review are disabled.
          </div>
        ) : null}
        <main className="flex-1 px-4 py-6 md:px-8 md:py-8">
          <Outlet context={{ searchQuery }} />
        </main>
      </div>
      <MobileNav />
    </div>
  );
}
