---
name: Phase 220 - Scoped device-key access
overview: Restore per-device edge polling without granting cross-farm or neighboring-device access.
todos:
  - id: ws0-scoped-auth
    content: Accept both device-key headers on mixed routes and enforce farm and device boundaries
    status: completed
  - id: ws1-lifecycle
    content: Verify issue, list, config, command, acknowledgement and revocation with legacy keys disabled
    status: pending
  - id: ws2-live-recovery
    content: Verify migrated Pi polling and restart recovery without replaying the old demo queue
    status: pending
isProject: false
---

# Phase 220 - Scoped device-key access

**Status:** in progress; focused handler and isolated HTTP smoke tests pass,
live Pi verification pending.
**Branch:** `feature/phase-220-device-key-access`, based on Phase 219.

## Scope

Use the existing edge authenticator, command queue and authorization helpers.
Device keys must belong to the requested farm, and the device-list response must
contain only the key's device. Preserve authorized dashboard and explicitly
enabled legacy clients. Never enable the production shared key as a workaround.

## Verification

- `go test ./internal/handler/device ./internal/farmauthz`
- Phase 57 smoke: both key headers, own-device listing, foreign-farm rejection,
  heartbeat and revocation with `PI_LEGACY_KEY_DISABLED=true`. Passed against a
  separate local database initialized from schema and demo seed on 2026-11-10.
- `make audit-openapi`; root and embedded specifications must match.
- Complete config/queue/ack negative tests and real LED-only Pi recovery before
  closing this phase. No live appliance commands or production test fixtures.

The previous controller-heartbeat changes in the working tree remain separate
until their Python validation and commit scope have been reviewed.