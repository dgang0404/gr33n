# gr33n roadmap

One page, read top to bottom, no phase-hopping required. gr33n ships in small
numbered **phases** (a phase = one focused change, with its own plan doc and
closure tests) — but you never need to read all 200+ of them to understand
where the project is or where it's going. That's what this page is for.

**Status:** every phase below is **shipped on `main`** unless marked
otherwise. Phase 218 is proposed for the first live tent; hardware qualification
and LED / blink-light validation precede unattended crop control.

For what the app actually *does* today, read the [README](../../README.md).
This page is history + direction, not features.

---

## Eras, in order

Each row is a stretch of phases that shipped one coherent piece of the
product. Follow the link only if you want implementation-level detail —
the description here is meant to be enough on its own.

| Era | Phases | What shipped |
|-----|--------|---------------|
| **Foundation** | 10–39 | Core CRUD (farms, zones, sensors, actuators), automation rules & schedules, fertigation programs, cost tracking, the first Pi edge client and offline queue. |
| **Farmer UX** | 40–67 | Whole-app polish pass for a real farmer (not a developer) — mobile layout, plain-language copy, the Pi Setup Wizard, push-to-talk field mode, and Guardian's first LLM-driven proposal cards (propose → Confirm, nothing silent). |
| **SPA workspaces** | 68–81 | Rebuilt the dashboard as single-page workspaces (Water, Light, Climate, Hardware, Money) instead of one long scrolling page. |
| **Crop intelligence** | 82–110 | Crop catalog moved into Postgres (~50 profiles with EC/DLI/photoperiod targets), domain enums served from the API instead of hardcoded in the UI, plant/cycle records bound to the catalog. |
| **Guardian model selection & hardening** | 111–118 | In-app Ollama model picker and pull workflow, security hardening (registration modes, login rate limits, JWT out of query strings), docs refresh. |
| **Virtual Pi wiring arc** | 119–123 | `/virtual-pi` — a graphical 40-pin board for wiring relays without touching a terminal, config export with drift detection, **Notify Pi to reload** for synced devices. |
| **Guardian eval & docs depth** | 122, 116–118 | `make guardian-eval` model-quality scoring, environment variable reference, upgrade/backup runbooks, API quickstart. |
| **Guardian polish & trust infra** | 124–162 | Citation deep links, accessibility pass (skip links, zone tab traps), Guardian Confirm→DB smoke coverage, answer-relevance guard against topic drift. |
| **Today — visual farm cockpit** | 163–177 | Replaced the AI-launcher homepage with **Today**: a spatial farm map (drag zone tiles over a background photo), attention strip, large-farm filters, farm pulse, and first-run coach marks. Guardian demoted to a single ask row instead of the front door. |
| **Online weather** | 178 | Optional live forecast (Open-Meteo, no API key) once a farm sets site coordinates. |
| **2026-07 sit-in arc** | 179–187 | Guardian UX pass, Help Library knowledge surfaces, multi-turn PR conversation smoke tests, and the task **Refine** chain (correct title/zone/due-date in the same session instead of starting over). |
| **Answer-quality audit** | 188–191 | Found and fixed real conversation bugs: off-topic template leak, RAG metadata leaking into chat replies, truncated list intros, and revise requests phrased as questions not being understood. |
| **Post-audit follow-through** | 192–201 | Fixed a due-date/title clobber bug, Help Library sticky-header overlaps, pending-proposal inbox and conversation view, session sidebar labels, accuracy-note persistence across reloads, and unified the knowledge/help surfaces. |
| **Janitorial consolidation** | 202–203 | No new features — paid down test and code duplication. Consolidated repeated UI closure-test assertions into canonical test files, merged duplicated backend helper functions and adjacent handler packages. |
| **Docs & navigation cleanup** | 204 | Product-first README, `docs/roadmap/README.md`, retired duplicate Phase 60 doc pile. |
| **Test debt + regression safety** | 205 | Fixed 24 pre-existing UI test failures (shared root cause: tests missing `gr33n_token` in localStorage); shipped `make check-ui-test-baseline` so future refactors can't add failures silently. Full suite green: 242 files / 1222 tests. |
| **docs/plans archive migration** | 206 | Moved ~198 shipped phase plans into `docs/plans/archive/` via scripted migration; 7 era hubs + meta plans stay at `docs/plans/` root. |
| **Natural farming + federation** | 207–212 | NF studio/process/UI/Guardian/switchover; dual-install Insert Commons drill (212). |
| **CI keep green** | 213 | Restored green GitHub Actions after a week of red `main`. Rule: when you change routes, OpenAPI, deep links, or plan files, update the matching CI gate in the same change. Plan: [`phase_213_ci_keep_green.plan.md`](../plans/phase_213_ci_keep_green.plan.md). |

---

## What's next

1. **Phase 218: first live tent (proposed, not shipped).** Reuse the existing Pi 4,
   qualify plug-in sensors and local smart sockets, and validate appliance safety
   before expanding to three tents. Parts shortlist and purchase gates:
   [Phase 218 plan](../plans/phase_218_first_live_tent.plan.md).

2. **LED / blink-light validation** on Farm A (seed already has lighting schedules).
   Runbook: [`docs/pi-light-simulation-runbook.md`](../pi-light-simulation-runbook.md).

3. Auth hardening or product backlog:
   [`docs/plans/product_backlog_operator_runtime.plan.md`](../plans/product_backlog_operator_runtime.plan.md).

**Rule of thumb (from 213):** change code CI audits → fix the gate in the same change.

## Where the detail actually lives

You should rarely need these, but if you do:

- **[`docs/phase-14-operator-documentation.md`](../phase-14-operator-documentation.md)** — the exhaustive phase-by-phase index (every phase, every closure test, every migration).
- **`docs/plans/archive/phase_N_*.plan.md`** — closed phase plans (most shipped phases live here after Phase 206).
- **`docs/plans/phase_N_*.plan.md`** — era hub docs and recent meta plans only at the top level.
- **[`CHANGELOG.md`](../../CHANGELOG.md)** — operator-visible changes only, newest first.
