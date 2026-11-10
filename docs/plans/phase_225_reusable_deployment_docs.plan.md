---
name: Phase 225 - Reusable deployment documentation
overview: Replace personal deployment examples and document independent hosting, hardware and AI choices with truthful rollout gates.
todos:
  - id: ws0-neutral-examples
    content: Replace personal installation addresses with explicit examples and preserve private configuration
    status: completed
  - id: ws1-choice-and-index
    content: Align README/connectivity guidance and index phases 219-225 with their local branches
    status: completed
  - id: ws2-deployment-review
    content: Qualify fresh and existing deployment bootstraps after resolving migration baseline and history handling
    status: pending
isProject: false
---

# Phase 225 - Reusable deployment documentation

**Status:** in progress; documentation and deployment groundwork, not a live rollout.
**Branch:** `feature/phase-225-deployment-docs`, based on Phase 224.

## Scope

Installation examples use `192.168.1.50` explicitly as a replaceable LAN address,
not an operator-specific endpoint. Keep environment files, invitation codes,
private credentials, farm uploads and old edge queues out of Git/build contexts.

The earlier server Compose, image/proxy, secret-initialization and invitation-UI
files are preserved as deployment groundwork. Compose and both shell syntax
checks pass. A temporary fixture verified mode 600, idempotent secrets and
symlink rejection. Existing registration UI tests pass, and local links in the
edited guides and seven phase plans resolve.

The Phase 216 applied-migration edit remains deliberately uncommitted and
unchanged. The replay-based bootstrap is not release-qualified independently of
that local patch: fresh-schema overlap and existing-schema upgrades still need
the Phase 224 baseline/ledger work. Do not deploy this branch as a completed
migration solution. No production bootstrap or host restart was run here.

On-farm, cloud-hosted and hybrid APIs are legitimate independent choices from
wired/HAT, wireless or mixed hardware and local/cloud/no AI. Describe the actual
connection each configured service needs; a telemetry queue or cached UI does
not establish autonomous control while the API is unavailable.

The roadmap lists the seven stacked local feature branches. Each branch includes
earlier phase commits; this is a dependency chain, not seven independent patches.
The operator performs pushes. No tokens, remote pushes or PRs are required for
local commits. Hardware and remaining security/migration gates stay open.

## Verification

Check plan inventory, local documentation links, sanitized examples, shell
syntax, production Compose interpolation using dummy credentials, and existing
registration UI tests. Review deployment files separately from an already-applied
migration edit; do not silently include unrelated work or erase it. No actual
host address, Wi-Fi profile, credential or service is changed by these examples.