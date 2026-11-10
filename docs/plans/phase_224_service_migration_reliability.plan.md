---
name: Phase 224 - Service and migration reliability
overview: Decouple optional AI availability from core service lifecycle and establish a safe migration-ledger adoption path.
todos:
  - id: ws0-optional-ai
    content: Make optional AI startup probing asynchronous and non-fatal
    status: completed
  - id: ws1-service-lifecycle
    content: Cancel background loops and drain HTTP on SIGINT or SIGTERM
    status: completed
  - id: ws2-migration-ledger
    content: Add ordered checksum history and locking with explicit verified baselining for existing installations
    status: pending
  - id: ws3-restore-and-recovery
    content: Prove fresh install, upgrade, restore, rollback and power recovery on isolated and then operator-approved targets
    status: pending
  - id: ws4-domain-boundaries
    content: Incrementally document domain ownership and route policies without a microservice rewrite or bulk renaming
    status: pending
isProject: false
---

# Phase 224 - Service and migration reliability

**Status:** in progress; service fixes tested, migration rollout not implemented.
**Branch:** `feature/phase-224-service-reliability`, based on Phase 223.

## Service lifecycle

The optional LLM reachability probe runs asynchronously with a 15-second deadline
and reports unavailability without exiting the API. Core database health and
automation do not wait for the probe. Configured AI routes remain enabled so a
recovered provider can serve later requests; this does not promise offline AI.
Probe logs omit endpoints, credentials and provider error bodies.

SIGINT/SIGTERM cancels the shared background-worker context and drains HTTP for
up to 15 seconds. The HTTP server is closed if draining exceeds that deadline.
Focused HTTP tests cover an unavailable AI endpoint, continued health responses,
request bounds and clean cancellation. A production binary also started against
the isolated fixture database with AI enabled and its endpoint refusing
connections; `/health` returned 200 and SIGINT stopped the process. Hardware
power recovery and deployed-host restart verification remain open.

## Migration adoption requirements

The existing server/local bootstrap and smoke harness replay migrations. The
base schema includes some later migration objects, and a pending local Phase 216
repeatability change predates this phase. Do not silently checksum/bless this
history, rewrite applied migrations, wipe databases or auto-baseline by date.

Before enabling a ledger:

1. Inventory schema/migration overlap on both an empty database and a restored
   existing snapshot. Record exact software/schema provenance and checksums.
2. Select one established runner or a small shared implementation, with a
   database advisory lock, deterministic filename order and immutable SHA-256
   records. Reuse it across bootstrap, upgrade and test harnesses.
3. Reject checksum drift and incomplete history. Existing installations require
   an explicit operator-reviewed baseline, not inference from one enum/table.
4. Classify transaction-sensitive migrations, including enum changes and any
   explicit transaction statements. A failed/partial migration must never gain
   a successful ledger entry. Test crashes, retries and simultaneous runners.
5. Test backup/restore and rollback on isolated targets before changing a live
   farm. Preserve uploads, device credentials and queue isolation; never replay
   the old simulated edge queue during recovery.

## Architecture boundary

Keep the modular monolith. Improve route policy, domain ownership and hardware
module boundaries as those areas are touched, with negative authorization tests.
Large source files alone do not justify a rewrite or a second command consumer.
Document optional AI health separately from core readiness and distinguish WAN
loss, API loss, cached UI and buffered telemetry in operator-facing status.