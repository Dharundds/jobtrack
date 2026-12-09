# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added
- Demo mode (`DEMO_MODE=1`, `make demo`, `docker-compose.demo.yml`) with fictional data; no Google setup needed.
- Single Applications home: status filters with counts, "Needs attention" list, next-step column, sorting.
- Light ("calm") theme and a refined dark theme.
- Regroup tool in Settings to merge or repair wrongly grouped applications.
- OpenAI-compatible LLM provider support (NVIDIA preset), retries with backoff, honest connection test.
- Docker image that serves the built UI from the backend.

### Changed
- Auto-acknowledgement emails now count as Applied rather than Replied.
- "Awaiting my reply" ignores no-reply senders and rejected applications.
- Settings page reorganised into tabs with per-section saving.

### Removed
- Board and Overview pages (replaced by the Applications home).
