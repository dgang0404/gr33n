# What needs a connection — and to what

gr33n supports **on-farm, cloud-hosted and hybrid** deployments. Hosting, hardware
transport and AI placement are independent choices. Each feature needs a working
connection to the services you configured, which may be on the same host, LAN,
private overlay or public internet. No topology implies universal offline control.

Related: [offline-or-intranet-deployment.md](offline-or-intranet-deployment.md)
(how to lay out hosts for a no-WAN site), [environment-variables.md](environment-variables.md)
(the variables referenced below), [home-network-ip-management-playbook.md](home-network-ip-management-playbook.md)
(DHCP reservations, hostnames instead of raw IPs, external uptime monitoring —
for multi-box home lab setups). Guardian **129–139** shipped awakening, runtime, QA, and inference profiles — see the [next-level roadmap](plans/archive/phase_129_139_guardian_next_level_roadmap.plan.md).

## Three connection tiers

| Tier | Meaning |
|------|---------|
| **None** | Runs entirely in the browser/Pi/API process; no network call at all |
| **LAN only** | Talks to another service on your network (or `127.0.0.1`/loopback) — never needs the public internet |
| **WAN required** | Needs to reach a service on the public internet |

A site without WAN can use qualified local services with dependencies and models
prepared in advance. A cloud API or inference endpoint needs the network path to
that endpoint. Losing WAN while a local API remains reachable differs from losing
the API itself. Queued telemetry and a cached dashboard do not run server schedules.

## Feature matrix

| Feature | Tier | Detail |
|---------|------|--------|
| Dashboard, zones, sensors, alerts, tasks, schedules | API connectivity | Browser to API to Postgres. A local deployment can use LAN; a cloud API requires its network path |
| Actuator control (manual + automation rules) | API and qualified hardware connectivity | Pi pulls commands from the API, then uses a qualified GPIO/HAT/local-device path. API outage is not autonomous schedule execution |
| Pi sensor/actuator edge loop | Configured API connectivity | Posts telemetry and pulls commands from the configured API. Telemetry may queue while unreachable; control guarantees require separate qualification |
| **Virtual Pi** (`/virtual-pi`) | API connectivity | Wiring/config generation uses the API; Notify Pi to reload requires the edge to reach that API |
| PWA offline queue (Tasks create/status) | None while queued; API for sync | Supported browser changes queue locally and sync when the configured API is reachable; this does not queue arbitrary actuator control |
| **Guardian chat** | Configured inference connectivity | Local inference can run without WAN after preparation. A compatible cloud provider needs WAN and its credentials; cloud AI does not work offline |
| **Guardian model switch** | Depends on operation | Selecting an available model does not download weights. Loading choices, saving farm defaults and inference can still require API/provider requests |
| **Guardian "Pull model into Ollama" (admin action)** | **WAN required** | Calls Ollama's `/api/pull`, which downloads model weights from Ollama's public registry. This is the one model-related action that needs internet — unless you've mirrored models internally (see air-gap notes below) |
| Guardian RAG retrieval (field guides, farm data grounding) | Database and embedding connectivity | `EMBEDDING_BASE_URL` may be local or remote; model/index availability is separate from cached UI |
| Guardian image understanding (`LLM_VISION_MODEL`, zone photo "Ask Guardian") | Configured vision connectivity | Uses the configured vision endpoint, which may differ from chat; provider capability must be verified |
| Receipt photo → cost entry | Configured vision connectivity | Same configured vision dependency; no blanket offline guarantee |
| Data Commons opt-in (aggregate sharing to Insert Commons) | **WAN required** | Explicit opt-in per farm; posts to `insertcommons.org`. Off by default — nothing leaves your server unless you turn this on |
| Commons catalog browsing (crop/recipe packs shipped with gr33n) | API/database connectivity | Uses installed catalog data, not a live external catalog fetch; a cloud-hosted API still needs its network path |
| Software updates (`git pull`), first-time `npm ci` / `go mod download` | WAN required | One-time or occasional — not part of day-to-day operation |
| Pulling container images / OS packages | WAN required | One-time setup step; mirror internally for a true air-gap (see [offline-or-intranet-deployment.md](offline-or-intranet-deployment.md)) |

## The short answer to "does switching the LLM need a connection?"

**Selecting an available model is different from downloading one.**

- Picking a model already installed in a local Ollama deployment does not require
  downloading weights. The browser still needs the API for model listings and
  persisted settings; the API needs the inference endpoint for the response.
- **Downloading a new model** you don't have yet (the "Pull model into Ollama"
  admin control, or running `ollama pull <model>` yourself): needs internet,
  because the weights come from Ollama's public model registry.

Once a local model is pulled, its weights live on that host's disk. Using it
requires the API-to-inference connection, not a new internet download. This does
not describe a cloud provider's storage or connectivity requirements.

**Why the first reply after a restart is slow:** if the model selector shows a
**"cold"** hint, it means Ollama hasn't loaded that model into RAM/VRAM yet.
The first chat message triggers that load from local disk — it can take
anywhere from a few seconds to a couple of minutes depending on model size
and hardware, but it is 100% local (no internet, no download). Subsequent
messages are fast because the model stays warm in memory until Ollama evicts
it for inactivity or another model is requested.

**Grounded chat while Ollama is busy:** when farm context triggers RAG
embedding, Ollama may be slow on `GET /v1/models` even though the daemon is
healthy. The API uses a longer local probe (12s default), retries unreachable
probes after 2s, and treats a live `GET /api/ps` as reachable so grounded turns
are not rejected with a false "LLM unreachable" error.

## Air-gapped sites

If you have zero WAN access at the install site:

1. Pull every model you'll need **before** going on-site (or on a connected
   machine, then copy the Ollama model store over).
2. Place required API/database/inference services locally and test WAN-disconnected
  startup, timekeeping, authentication, edge routing and recovery. Do not infer
  these guarantees merely from a configured local address.
3. Skip Data Commons opt-in — it has no offline equivalent by design.
4. See [offline-or-intranet-deployment.md](offline-or-intranet-deployment.md)
   for host layout and `LLM_BASE_URL` / `EMBEDDING_BASE_URL` wiring.

---

*Added 2026-07-03 in response to an operator question about whether switching
Guardian models needs internet.*
