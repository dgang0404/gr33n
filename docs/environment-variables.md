# Environment variables reference

**Canonical template:** [`.env.example`](../.env.example) at the repo root (copy to `.env`, then `.env.local` overrides).

The API loads `.env` and `.env.local` automatically when started from the repo root. Process environment always wins over files.

**UI (separate):** [`ui/.env.example`](../ui/.env.example) — typically `VITE_API_URL=http://localhost:8080`.

---

## Core API

| Variable | Default | Purpose |
|----------|---------|---------|
| `DATABASE_URL` | peer-auth DSN in dev | PostgreSQL connection string |
| `PORT` | `8080` | HTTP listen port |
| `AUTH_MODE` | `production` | `dev` \| `auth_test` \| `production` (dev/auth_test require `-tags dev` build) |
| `JWT_SECRET` | — | Required when `AUTH_MODE` ≠ `dev` |
| `PI_API_KEY` | — | Legacy shared Pi edge key (prefer per-device keys) |
| `PI_LEGACY_KEY_DISABLED` | `false` | When `true`, reject shared `PI_API_KEY` auth |
| `REGISTRATION_MODE` | invite in prod | `open` \| `invite` \| `closed` |
| `AUTH_LOGIN_MAX_PER_MINUTE` | `10` | Login rate limit per IP |
| `CORS_ORIGIN` | `http://localhost:5173` | Allowed browser origin |
| `LOG_FORMAT` | text | Set `json` for structured slog |
| `AUTH_DEBUG_LOG` | off | Log auth rejection reasons (no tokens) |
| `ADMIN_USERNAME` | `admin` | Env-admin username |
| `ADMIN_PASSWORD_HASH` | — | bcrypt hash (prefer `~/.gr33n/admin.hash`) |
| `ADMIN_BIND_USER_ID` | demo UUID | JWT `user_id` for env-admin and sole server registration-invite administrator. Set to a verified operator account UUID in production; farm ownership alone does not grant server-wide invitation authority. |
| `ADMIN_BIND_EMAIL` | `dev@gr33n.local` | JWT email for env-admin |
| `OPENAPI_UI` | on in `-tags dev` | Serve `/openapi` Redoc browser (`true`/`false`) |

---

For the separate production server Compose example, set
`GR33N_ADMIN_BIND_USER_ID` in the private `.env.server` to the verified operator's
account UUID. It maps to `ADMIN_BIND_USER_ID`; the Compose default is the nil UUID
(no invitation administrator), not the demo user. `GR33N_ADMIN_BIND_EMAIL` is an
optional env-admin identity label. Neither setting creates an account or changes
its password. See [installation](../INSTALL.md#headless-lan-server-docker-compose).

## Automation & device health

| Variable | Default | Purpose |
|----------|---------|---------|
| `AUTOMATION_SIMULATION_MODE` | `true` | When true, worker logs actions without GPIO |
| `AUTOMATION_COOLDOWN_SECONDS` | worker default | Min seconds between rule re-fires |
| `DEVICE_OFFLINE_AFTER_SECONDS` | `900` | Stale heartbeat → offline + alert |
| `DEVICE_COMMAND_TTL_SECONDS` | `900` | Stop delivering pending commands after this many seconds (`0` disables). |
| `DEVICE_COMMAND_ACK_TIMEOUT_SECONDS` | `1800` | Mark a claimed command `unknown` after this long without acknowledgement (`0` disables). A late acknowledgement can resolve it; it is not retried. |

---

## Farm Guardian / LLM

| Variable | Default | Purpose |
|----------|---------|---------|
| `AI_ENABLED` | `true` when unset | Master switch — `false` = Lite mode (no `/v1/chat`, no RAG synthesis) |
| `LLM_BASE_URL` | — | OpenAI-compatible chat endpoint (e.g. Ollama `http://127.0.0.1:11434/v1`) |
| `LLM_MODEL` | — | Default chat model id |
| `LLM_API_KEY` | — | Bearer token when provider requires it |
| `LLM_TIMEOUT_SECONDS` | `666` | HTTP timeout for chat completions |
| `LLM_MAX_TOKENS` | model default | Cap completion tokens |
| `LLM_TEMPERATURE` | model default | Sampling temperature |
| `LLM_RETRY_MAX_ATTEMPTS` | `3` | Retries on transient LLM failures |
| `LLM_RETRY_BACKOFF_MS` | `500` | Initial retry backoff |
| `LLM_VISION_MODEL` | — | Vision model for photo analysis |
| `LLM_VISION_BASE_URL` | `LLM_BASE_URL` | Vision API base |
| `LLM_VISION_API_KEY` | `LLM_API_KEY` | Vision API key |
| `GUARDIAN_LLM_PROPOSALS` | `false` | LLM-generated Confirm proposals |
| `GUARDIAN_COST_GUARD` | on in production | `off` disables token caps |
| `CHAT_COST_WINDOW_HOURS` | `24` | Rolling window for token caps |
| `CHAT_COST_MAX_TOKENS_PER_USER` | `200000` when guard on | Per-user cap → HTTP 429 |
| `CHAT_COST_MAX_TOKENS_PER_FARM` | `0` | Per-farm cap (0 = disabled) |
| `CHAT_SESSION_TTL_DAYS` | `30` | Prune old chat sessions (`0` = off) |
| `CHAT_SESSION_PRUNE_INTERVAL_HOURS` | `24` | Prune loop interval |
| `CHAT_SESSION_PRUNE_STARTUP_DELAY_SECONDS` | `30` | Delay before first prune |
| `GUARDIAN_OLLAMA_AUTO_PULL` | — | Auto-pull missing Ollama models |
| `GUARDIAN_OLLAMA_PULL_TIMEOUT_SECONDS` | — | Timeout for model pull |
| `GUARDIAN_OLLAMA_SHOW_CONCURRENCY` | — | Parallel `ollama show` during discovery |
| `GUARDIAN_GROUNDED_TIMEOUT_SECONDS` | `max(1500, LLM_TIMEOUT_SECONDS)` | Grounded `/v1/chat` HTTP timeout floor (farm counsel on CPU). Per-farm override: `guardian_grounded_timeout_seconds` via Settings (Phase 138). |
| `GUARDIAN_EARLY_SSE` | on | `0`/`false` disables early SSE phase status before prompt build |
| `GUARDIAN_INLINE_WARMUP_ON_SEND` | on | `0`/`false` skips inline chat preload on grounded send |
| `GUARDIAN_AUTO_DORMANT_MINUTES` | `0` (off) | After N idle minutes with no chat/warmup, unload the warm chat model (Phase 163). Settings shows countdown when ready. |
| `GUARDIAN_EVAL_TIMEOUT_SECONDS` | inherits grounded timeout | `cmd/guardian-eval` / `make guardian-qa-smoke` HTTP client timeout |
| `GUARDIAN_EVAL_SUITE_TIMEOUT_HOURS` | `12` | Wall-clock budget for one `guardian-eval` process (all prompts in `-suite`). Laptop batched smoke-all relies on this instead of the old hard 4h cap. |
| `GUARDIAN_EVAL_PROMPT_COOLDOWN_SECONDS` | `60` on cpu-16gb / unset profile; else `0` | Pause between eval prompts (Phase 211.06). Set `0` to disable. Slow turns (≥20m) bump cool-down to ≥90s. |
| `GUARDIAN_QA_FAIL_ON_REGRESSION` | unset; smoke-all defaults `1` | When `1`, guardian-eval exits non-zero on fixture fail/timeout (same as `-fail-on-regression`) |
| `GUARDIAN_RELEVANCE_MIN` | `0.35` | Embed cosine floor for `low_relevance` on turn debug (Phase 145) |
| `GUARDIAN_RAG_MAX_CHUNKS_FIELD_GUIDE` | — | Max `field_guide` chunks kept after agronomy retrieval filter (Phase 145; e.g. `5` on cpu laptop) |
| `GUARDIAN_GROUNDED_ANSWER_MAX_CHARS` | `2500` when effective ctx ≤ 4096 | Max assistant answer length after finalize trim (Phase 145) |
| `GUARDIAN_ANSWER_CRITIQUE` | `0` (off) | Optional YES/NO LLM gate on eval/smoke (`1` enables; GPU-oriented) |
| `GUARDIAN_EFFECTIVE_CONTEXT_OVERRIDES` | — | Comma `model=ctx` overrides for rope/context discovery (e.g. `phi3:mini=4096`) |
| `GUARDIAN_EVAL_LOG` | — | API log path for `cmd/guardian-eval` / smoke log correlation |
| `GUARDIAN_EVAL_REPORT` | — | Write eval summary JSON to this path |
| `GUARDIAN_EVAL_TOKEN` | — | JWT for `cmd/guardian-eval` and `make guardian-qa-smoke` |
| `GUARDIAN_EVAL_WARMUP_TIMEOUT` | `90` on cpu-16gb tune profile | Max seconds to wait for chat model warmup during eval/smoke |
| `GUARDIAN_INFERENCE_PROFILE` | — | e.g. `gpu-server` — selects GPU-oriented inference behavior |
| `GUARDIAN_LEAVE_PENDING_HOURS` | — | Hours before pending proposals expire in eval harness |
| `GUARDIAN_QA_RUNS_DIR` | — | Directory for persisted Guardian QA smoke run JSON artifacts |
| `GUARDIAN_TUNE_PROFILE` | — | Laptop tune profile (e.g. `cpu-16gb`) for eval warmup defaults |
| `STT_BASE_URL` | — | Local speech-to-text (Whisper-compatible) — enables `/v1/chat/stt` |

---

## Weather forecast (Phase 178)

| Variable | Default | Purpose |
|----------|---------|---------|
| `WEATHER_PROVIDER` | `off` | `off` \| `openmeteo` \| `openweather` \| `visualcrossing` |
| `OPENWEATHER_API_KEY` | — | Required when `WEATHER_PROVIDER=openweather` |
| `VISUALCROSSING_API_KEY` | — | Required when `WEATHER_PROVIDER=visualcrossing` |
| `WEATHER_CACHE_MINUTES` | `30` | Reuse cached API row before refetch |
| `WEATHER_FETCH_TIMEOUT_SEC` | `8` | Outbound forecast HTTP timeout |

Farm-level opt-in: Settings → Farm site → **Use live weather forecast** (`meta_data.weather_forecast_enabled`). Same section: **Temperature display** °F / °C (`meta_data.temperature_unit`). Sun times (Tier 1) work without these vars.

See [phase_178_online_weather_forecast.plan.md](plans/archive/phase_178_online_weather_forecast.plan.md).

---

## RAG & embeddings

| Variable | Default | Purpose |
|----------|---------|---------|
| `EMBEDDING_API_KEY` | — | Embedding provider key (`rag-ingest` CLI) |
| `EMBEDDING_BASE_URL` | — | Embedding API base |
| `EMBEDDING_MODEL` | — | Embedding model name |
| `EMBEDDING_DIMENSION` | — | Vector dimension |
| `EMBEDDING_TIMEOUT_SECONDS` | `600` | Embedding HTTP timeout — raise (e.g. `900`) if Settings **Re-ingest** times out while the chat model is loaded |
| `RAG_INGEST_UPDATED_AFTER` | — | Incremental ingest watermark (RFC3339) |
| `RAG_SYNTHESIS_MAX_PER_MINUTE` | `30` | Global rate limit on `POST .../rag/answer` |
| `RAG_SYNTHESIS_MAX_PER_MINUTE_PER_FARM` | `0` | Per-farm synthesis limit |
| `CROP_CATALOG_SOURCE` | `db` | `db` \| `yaml` for crop catalog |
| `AGRONOMY_FIELD_GUIDES_SOURCE` | `db` | Field guide source |
| `CROP_LIBRARY_PATH` | — | Legacy YAML crop library path |

---

## Push notifications (FCM)

| Variable | Default | Purpose |
|----------|---------|---------|
| `FCM_SERVICE_ACCOUNT_JSON` | — | Inline Firebase service account JSON |
| `GOOGLE_APPLICATION_CREDENTIALS` | — | Path to service account file |

See [push-notifications playbook](push-notifications-operator-playbook.md) if present, or INSTALL.md.

---

## File / receipt storage

| Variable | Default | Purpose |
|----------|---------|---------|
| `FILE_STORAGE_BACKEND` | `local` | `local` \| `s3` |
| `FILE_STORAGE_DIR` | `./data/files` | Local blob root |
| `FILE_STORAGE_SIGNED_URL_TTL_SECONDS` | `300` | Download URL TTL |
| `S3_BUCKET` | — | S3 bucket name |
| `S3_REGION` | — | AWS region |
| `S3_ENDPOINT` | — | Custom S3-compatible endpoint |
| `S3_PREFIX` | — | Key prefix inside bucket |
| `S3_ACCESS_KEY_ID` | — | S3 access key |
| `S3_SECRET_ACCESS_KEY` | — | S3 secret |
| `S3_USE_PATH_STYLE` | `false` | Path-style URLs (MinIO etc.) |
| `S3_DISABLE_HTTPS` | `false` | HTTP-only endpoints (dev/test) |

See [backup-restore-runbook.md](backup-restore-runbook.md).

---

## Insert Commons (optional)

| Variable | Default | Purpose |
|----------|---------|---------|
| `INSERT_COMMONS_INGEST_URL` | — | Farm API → receiver POST URL |
| `INSERT_COMMONS_SHARED_SECRET` | — | HMAC shared secret |
| `INSERT_COMMONS_PSEUDONYM_KEY` | — | Farm pseudonym salt |
| `INSERT_COMMONS_RECEIVER_LISTEN` | `:8765` | Receiver listen address |
| `INSERT_COMMONS_RECEIVER_ALLOW_INSECURE_NO_AUTH` | off | Local pilots only |
| `INSERT_COMMONS_RECEIVER_RETENTION_DAYS` | `90` | Receiver row retention |

---

## Security headers

| Variable | Default | Purpose |
|----------|---------|---------|
| `SECURITY_HSTS_ENABLED` | off | Send Strict-Transport-Security |
| `SECURITY_CSP_REPORT_ONLY` | off | CSP report-only mode |

---

## Domain / misc

| Variable | Default | Purpose |
|----------|---------|---------|
| `STRICT_PROGRAM_STAGE_MATCH` | off | Strict fertigation program stage matching |
| `DEV_SEED_PROFILE` | — | Dev reset profile (`small_indoor`, etc.) |
| `TIMESCALE_RETENTION_DAYS` | — | Dev DB retention helper |

---

## Parity check

```bash
make audit-env   # scripts/env_reference_parity.sh
```
