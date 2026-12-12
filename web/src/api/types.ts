/** API types matching Go JSON responses. */

export type ApplicationStatus =
  | "applied"
  | "replied"
  | "interview"
  | "offer"
  | "rejected";

export type AuthStatus = {
  connected: boolean;
  email?: string;
  last_synced_at?: string;
  /** Server is running on fictional demo data; Gmail and LLM actions are off. */
  demo?: boolean;
};

export type Application = {
  id: number;
  company: string;
  role: string;
  status: ApplicationStatus;
  source: string;
  applied_at?: string;
  notes: string;
  status_overridden: boolean;
  last_inbound_at?: string;
  last_outbound_at?: string;
  awaiting_my_reply: boolean;
  days_since_last_activity: number;
  next_interview_at?: string;
  thread_id?: string;
  created_at: string;
  updated_at: string;
  last_activity_at: string;
  /** Applied, with no word for two weeks or more. Computed by the server. */
  ghosted: boolean;
};

export type Message = {
  id: number;
  direction: "in" | "out";
  from_addr: string;
  to_addr: string;
  subject: string;
  snippet: string;
  body_excerpt: string;
  received_at: string;
  event_type: string;
  classified_by?: string;
  thread_id?: string;
  gmail_id?: string;
};

export type TimelineEvent = {
  id: number;
  type: string;
  occurred_at: string;
  message_id?: number;
  details: Record<string, unknown>;
};

export type ApplicationDetail = {
  application: Application;
  messages: Message[];
  events: TimelineEvent[];
  needs_llm_review?: boolean;
};

export type ReviewLLMResult = {
  action: "updated" | "deleted";
  reason?: string;
  application?: Application;
  application_deleted: boolean;
};

export type Rule = {
  id: number;
  field: "subject" | "body" | "from";
  pattern: string;
  event_type: string;
  priority: number;
  enabled: boolean;
};

export type SyncStatus = {
  running: boolean;
  last_synced_at?: string;
  last_error?: string;
  processed?: number;
  classifier?: "llm" | "rule";
  sync_phase?: "fetch" | "classify" | "group";
  classify_total?: number;
  classify_done?: number;
  llm_reviewed?: number;
  applications_linked?: number;
  llm_classify_running?: boolean;
  llm_classify_error?: string;
};

export type LLMClassifyPending = {
  /** Pipeline applications not yet fully LLM-reviewed. */
  pending: number;
  /** Synced mail stored but not linked to any application (not shown in the UI). */
  unlinked_messages?: number;
};

export type Stats = {
  total_applications: number;
  by_status: Record<string, number>;
  response_rate: number;
  avg_days_to_first_reply: number;
};

export type Settings = {
  sync_interval_minutes: number;
  gmail_query: string;
  llm_base_url: string;
  llm_model: string;
  llm_api_key_set: boolean;
  llm_concurrency: number;
};

export type ApiErrorBody = {
  error: {
    code: string;
    message: string;
  };
};

export type ApplicationsListParams = {
  status?: string;
  q?: string;
  awaiting_reply?: boolean;
  sort?: ApplicationSortField;
  dir?: "asc" | "desc";
};

export type ApplicationSortField = "last_activity" | "applied_at" | "company" | "role" | "status";

export type PatchApplicationInput = {
  company?: string;
  role?: string;
  status?: ApplicationStatus;
  notes?: string;
};

export type MergeApplicationsInput = {
  target_id: number;
  source_ids: number[];
};

export type PatchSettingsInput = {
  sync_interval_minutes?: number;
  gmail_query?: string;
  llm_base_url?: string;
  llm_model?: string;
  /** Set to update key; omit to leave unchanged; empty string clears */
  llm_api_key?: string;
  llm_concurrency?: number;
};

export type CreateRuleInput = {
  field: Rule["field"];
  pattern: string;
  event_type: string;
  priority?: number;
  enabled?: boolean;
};

export type PatchRuleInput = Partial<CreateRuleInput>;

export type RegroupLine = { kind: "move" | "merge" | "rename" | "delete" | "create" | "remove" | "status"; text: string; detail?: string };

export type RegroupResult = {
  dry_run: boolean;
  empty: boolean;
  summary: { messages_moved: number; merges: number; new: number; renames: number; deleted: number; ignored: number; reclassified: number };
  lines: RegroupLine[];
};
