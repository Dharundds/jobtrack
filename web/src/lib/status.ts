import type { ApplicationStatus } from "@/api/types";

export const STATUS_LABELS: Record<ApplicationStatus, string> = {
  applied: "Applied",
  replied: "Replied",
  interview: "Interview",
  offer: "Offer",
  rejected: "Rejected",
};

export const BOARD_STATUSES: ApplicationStatus[] = [
  "applied",
  "replied",
  "interview",
  "offer",
  "rejected",
];

export const STATUS_COLORS: Record<ApplicationStatus, string> = {
  applied:
    "border-status-applied/35 bg-status-applied/10 text-status-applied dark:bg-status-applied/20",
  replied:
    "border-status-replied/35 bg-status-replied/10 text-status-replied dark:bg-status-replied/20",
  interview:
    "border-status-interview/35 bg-status-interview/10 text-status-interview dark:bg-status-interview/20",
  offer: "border-status-offer/35 bg-status-offer/10 text-status-offer dark:bg-status-offer/20",
  rejected:
    "border-status-rejected/35 bg-status-rejected/10 text-status-rejected dark:bg-status-rejected/20",
};

export const STATUS_DOT: Record<ApplicationStatus, string> = {
  applied: "bg-status-applied",
  replied: "bg-status-replied",
  interview: "bg-status-interview",
  offer: "bg-status-offer",
  rejected: "bg-status-rejected",
};
