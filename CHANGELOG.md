# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- Home page notice when there are duplicate applications or job-alert emails to clean up.
- Job-alert mail (LinkedIn suggestions, Indeed and Naukri alerts) is no longer linked to applications; the clean-up tool detaches what is already there.
- Stop button for a running bulk LLM review; finished results are kept.
- "Ghosted" filter and follow-up hint for applications with no reply in 14 days or more.
- Demo mode (`DEMO_MODE=1`, `make demo`, `docker-compose.demo.yml`) with fictional data; no Google setup needed.
- Single Applications home: status filters with counts, "Needs attention" list, next-step column, sorting.
- Light ("calm") theme and a refined dark theme.
- Regroup tool in Settings to merge or repair wrongly grouped applications.
- OpenAI-compatible LLM provider support (NVIDIA preset), retries with backoff, honest connection test.
- Docker image that serves the built UI from the backend.

### Fixed
- Bills, bank notices and newsletters no longer create applications. The clean-up tool removes those already created and repairs garbled company and role names.
- Message text was lost for emails with nested MIME parts (common from hiring systems), so rejections could be missed. The next sync re-reads affected messages once.
- A later acknowledgement no longer moves an application back from interview, offer or rejected.

### Changed
- Auto-acknowledgement emails now count as Applied rather than Replied.
- "Awaiting my reply" ignores no-reply senders and rejected applications.
- Settings page reorganised into tabs with per-section saving.

### Removed
- Board and Overview pages (replaced by the Applications home).
