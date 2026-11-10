---
name: Phase 222 - Dependency and runtime hardening
overview: Remediate reachable advisories and bound public API resource use without breaking streaming workflows.
todos:
  - id: ws0-dependencies
    content: Upgrade vulnerable Go and compatible UI packages and run dependency gates
    status: completed
  - id: ws1-http-bounds
    content: Bound request bodies, header/read/idle timeouts, login state and query-token routes
    status: completed
  - id: ws2-remaining-exposure
    content: Review remaining advisories, trusted proxies, device-key verification cost, STT responses and secret-bearing models
    status: pending
  - id: ws3-deployment-hardening
    content: Verify non-root images, protected static frontend headers, TLS, image/Python pinning and least-privilege Pi service recovery
    status: pending
isProject: false
---

# Phase 222 - Dependency and runtime hardening

**Status:** in progress; not a completed security audit or production rollout.
**Branch:** `feature/phase-222-runtime-hardening`, based on Phase 221.

## Verified changes

- Fixed Go modules: x/net 0.60.0, x/text 0.42.0, grpc 1.83.1 and OTel SDK
  1.45.0, including required compatible transitive upgrades. Govulncheck reports
  zero reachable vulnerabilities on 2026-11-10; one imported-package and three
  required-module advisories remain outside detected call paths.
- Compatible npm fixes and brace-expansion 5.0.12 remove all high/critical
  findings. Six moderate and two low findings remain in build/test dependency
  paths (glob/minimatch/deepmerge and consumers). No forced PWA downgrade and no
  unreviewed allowlist entry. Release review of these findings is still required.
- JSON bodies capped at 2 MiB; other request bodies at 32 MiB, including chunked
  reads. Existing lower upload limits still apply. Known oversized bodies return
  413; streaming decoder errors retain each handler's error response.
- Header/read/idle deadlines are 10/30/90 seconds. No global write deadline is
  imposed on SSE/chat streams. Slow uploads must fit the read deadline.
- Login buckets have a 10,000-entry cap, bounded key lengths and expired-entry
  cleanup. Query JWTs are limited to the exact farm sensor-stream route.
- Development PostgreSQL binds loopback on the next container recreation. The
  already-running development container has not been restarted or reconfigured.

## Remaining security review

Define explicitly trusted proxy CIDRs before relying on forwarded client IPs;
verify both auth and device-IP history paths. Add pre-verification protection for
expensive device-key bcrypt work. Review registration/global request throttling,
STT response read limits, raw error leaks, direct database model serialization,
JWT browser storage and enforcing frontend CSP. These are tracked risks, not
claims of demonstrated exploitation or completed remediation.

Rootless image changes require writable upload/home volume qualification.
Do not remove the Pi operator's sudo access until tested administration and
physical recovery alternatives exist. Keep TLS, backup recovery, dependency
locks and image provenance in the production release checklist.

## Gates

`go test ./internal/authsecurity`, Phase 113/222 HTTP smokes, UI production build,
`govulncheck ./...` and `npm audit --audit-level=high` pass for the focused changes.
Full UI suite: 285 files / 1,460 tests passed. `make test-unit` passed with an
explicit isolated schema/demo-seed database. Its first run against the implicit
developer database failed the stored-citation audit on unresolved rows; those
records were not changed. `make audit-env` subsequently passed using temporary
ripgrep tooling installed outside the repository. No remote services were mutated.