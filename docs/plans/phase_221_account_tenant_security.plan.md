---
name: Phase 221 - Account and tenant security
overview: Close account takeover, invitation reuse and farm enumeration paths with explicit identity boundaries.
todos:
  - id: ws0-farm-isolation
    content: Bind farm listings to authenticated identity and reject cross-user queries
    status: completed
  - id: ws1-targeted-activation
    content: Require targeted administrator invitations for pending accounts and redeem atomically
    status: completed
  - id: ws2-negative-tests
    content: Test takeover, invitation authority, expiry, reuse and concurrent redemption
    status: completed
  - id: ws3-rollout-and-route-review
    content: Verify administrator provisioning, UI onboarding, and remaining by-ID tenant authorization paths before release
    status: pending
isProject: false
---

# Phase 221 - Account and tenant security

**Status:** in progress; security fixes and isolated database regressions pass.
**Branch:** `feature/phase-221-account-tenant-security`, based on Phase 220.

## Implemented

- Farm lists default to the caller's memberships. Another user's ID is forbidden.
- Only `ADMIN_BIND_USER_ID` can create or list server registration invitations.
- The additive migration adds nullable `target_email`. Existing generic codes
  remain valid for new accounts, never for claiming a pending account.
- Pending-account activation requires an unused, unexpired, email-matching code,
  including in open registration mode. Closed mode remains closed.
- Row locking and one transaction cover account/profile creation, conditional
  password activation, invitation consumption and commit. Concurrent redemption
  creates exactly one account; failures roll back all changes.

## Operator upgrade

Apply the new migration before deploying this API. Set `ADMIN_BIND_USER_ID` to
the verified operator's account UUID; do not assume the demo UUID identifies the
first registered owner. Existing logins and farm memberships are unchanged.
The operator can POST `/auth/invites` with `target_email` and `ttl_hours`, then
deliver the single-use code privately to the verified recipient. Do not list
codes in shared logs or use an untargeted bootstrap code for a pending account.

This does not implement email delivery or claim an email-provider verification
service. Secure delivery and recipient identity verification remain the server
administrator's responsibility. Registration invites do not add farm membership.

## Evidence and remaining gates

Phase 221 and existing administrator-invite HTTP smokes pass on an isolated local
database. Tests cover no code, unbound code, wrong email, expired code, successful
activation, reuse, ordinary-user denial and concurrent redemption. Complete the
remaining object-by-ID route audit, full UI gate and production administrator
rollout before calling this phase shipped. No production database was modified.