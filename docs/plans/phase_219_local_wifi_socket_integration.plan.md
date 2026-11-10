---
name: Phase 219 - Local Wi-Fi socket integration
overview: >
  Qualify one enclosed smart socket as an optional hardware path, select a
  documented local HTTP or MQTT interface, integrate it with existing Pi actuator
  dispatch, and prove real
  on/off/state behavior and failure handling before opening an implementation
  PR. Require WAN-independent control and headless SSH administration; qualify
  the operator's BSD01 without assuming firmware or SSH-server compatibility.
todos:
  - id: ws0-qualify-and-select
    content: "WS0: Identify exact BSD01 revision and local interface, or approve one replacement; record HTTP versus MQTT decision"
    status: pending
  - id: ws1-local-actuator-adapter
    content: "WS1: Add one local socket adapter to existing edge dispatch with verified state, bounded I/O and truthful outcomes"
    status: pending
  - id: ws2-config-security-and-ui
    content: "WS2: Integrate wiring/config sync, protected credentials, capability validation and operator status"
    status: pending
  - id: ws3-automated-fault-tests
    content: "WS3: Test HTTP/MQTT protocol behavior, existing command provenance, isolation, expiry, failure and recovery"
    status: pending
  - id: ws4-headless-offline-operations
    content: "WS4: Verify SSH/CLI administration, local-only startup and recovery, backup/restore and operation without WAN or the laptop"
    status: pending
  - id: ws5-real-plug-and-pr
    content: "WS5: Verify one actual plug on a supervised safe test load, capture evidence and open the scoped implementation PR"
    status: pending
isProject: false
---

# Phase 219 - Local Wi-Fi socket integration

**Status:** proposed; no socket adapter, firmware compatibility, or physical plug
behavior has been validated by this phase. No implementation PR is open.
**Created:** 2026-11-03.
**Owner relationship:** focused execution plan for socket qualification in WS0
and the local adapter in WS3 of [Phase 218](phase_218_first_live_tent.plan.md).
It does not replace that phase's sensor, appliance-safety or commissioning gates.

## Goal and current gap

For this operator's farm, the Pi should control enclosed Wi-Fi sockets for
future pumps and other approved loads. An implementation PR should follow a
working plug and recorded tests, not just a successful mock or vendor-phone-app
command. This is an additional hardware option, not a product-wide Wi-Fi-first
policy or a replacement for existing HAT/GPIO paths.

The operator also wants remote administration without moving equipment or
connecting a monitor for routine maintenance, and farm control independent of
the outside internet. The headless workflow below covers this qualified socket
integration, not universal support or safety certification for every farm load.

The EliteDesk server and Pi edge connection were verified on 2026-11-03;
neither host was reachable during the 2026-11-10 review. Current availability
and recovery remain unverified. The Pi was configured to use
a per-device API key and LED-test mode, with no live sensor/actuator bindings.
Its old simulated telemetry queue is isolated. Startup enablement is verified;
an actual shutdown/power-on recovery test is still required. Do not mix the old
demo queue into physical commissioning data or treat LED simulation as a plug test.

The existing [actuator factory](../../pi_client/gr33n_client.py) selects GPIO,
relay-HAT or simulation, not a local smart-socket transport. The existing
[MQTT telemetry bridge](../../pi_client/mqtt_telemetry_bridge.py) ingests sensor
readings; it is not an implemented bidirectional plug-control bridge. The
[MQTT playbook](../mqtt-edge-operator-playbook.md) also contains legacy shared-key
examples: they are not the credential model for this production deployment.

## Operator choices, not platform defaults

gr33n should let each operator choose a qualified wired/HAT-first, wireless-first
or mixed setup. HATs are not merely a fallback for Wi-Fi, and a farm using wired
sensors or relays must not need a broker or Wi-Fi configuration just to keep its
existing hardware path. Support remains specific to tested drivers and devices;
choice does not imply every product or protocol is already compatible.

This operator prefers local-control Wi-Fi sockets and, where qualified, wireless
humidity/temperature and moisture sensors to reduce wiring into the Pi. Reservoir
and mixing equipment are a later extension for this farm, not a universal gr33n
rollout order. Sensor support and appliance safety retain their separate gates.

This operator also prefers cloud-hosted Guardian inference rather than buying
local LLM hardware. Other operators may choose local inference or disable AI.
Cloud Guardian needs WAN access, but core monitoring, schedules and qualified
control must not require Guardian or an LLM connection. On WAN loss, report cloud
AI as unavailable while keeping local control independent; do not claim cloud AI
itself works offline. This phase does not configure or purchase an AI provider.

## Offline LAN and SSH requirement

**Required outcome: core farm monitoring and qualified control can operate with
the outside-internet connection disconnected while the local network remains
powered and connected.** Optional cloud services are unavailable during that
outage and must not be dependencies of the local control loop. Local
Wi-Fi is a LAN transport, not a requirement for internet or vendor-cloud access.
SSH also needs a network connection, over Ethernet or Wi-Fi; it does not replace
the radio, router or cabling.

- Use authenticated SSH to maintain the EliteDesk and Pi. An operator may run
  approved CLI/API commands through that SSH session, with the same permissions,
  queue and safety checks as dashboard commands.
- The Pi communicates with the qualified plug using its documented local HTTP
  or MQTT interface. Do not assume BSD01 runs an SSH server or can be flashed
  to provide one. SSH on the socket is not required for WAN-independent control.
- The server/worker, Pi service and any selected local broker must continue
  without an open SSH session, the operator's laptop, browser or assistant.
- Do not require vendor-cloud control, public DNS/NTP, online token renewal or
  a phone's mobile data for normal operation or recovery. Identify any cloud-only
  pairing/credential dependency explicitly; it blocks claiming fully local
  provisioning unless the operator approves and records that limitation.
- If eliminating local Wi-Fi itself becomes a requirement, qualify a wired
  controller/socket separately. Neither an SSH command nor an adapter can turn
  an unsupported Wi-Fi-only BSD01 into an Ethernet device.

## Transport decision

**Provisional preference: automated local HTTP calls from the Pi**, if the exact
qualified socket exposes a documented, authenticated LAN API with state readback.
This avoids adding a broker solely for one plug. "API calls" means a maintained
adapter executing normal gr33n commands, not repeated operator curl commands or
a dashboard making direct requests to the plug.

| Route | Selection condition | Required evidence |
|-------|---------------------|-------------------|
| Local HTTP adapter | Exact hardware/firmware supports a suitable documented local API | Absolute ON/OFF, state query, authentication, deadlines, restart behavior and WAN-disconnected operation |
| Local MQTT adapter | Qualified firmware requires MQTT or it provides a justified reliability/operations benefit | Local broker placement, authenticated connections, per-plug topic ACLs, command/result correlation, state freshness and reconnect behavior |
| Vendor cloud API | Not selected for this phase | Cloud/app success does not meet the local-first requirement |

Record the decision and rejected alternatives after WS0. Do not implement both
HTTP and MQTT speculatively. Use a maintained protocol client when suitable.
For MQTT, choose one execution owner: extend existing Pi actuator dispatch with
a socket adapter rather than adding a second competing command-consumer loop.
The API/server/worker remains the command source in either route:

```text
Dashboard / schedules / rules -> EliteDesk command queue -> Pi actuator dispatch
                                                        -> local HTTP socket
                                                        OR local broker -> socket
Socket state/result -> Pi -> existing command acknowledgement and event history
```

## WS0 - Qualify one exact socket

### Qualification record (2026-11-10)

- Branch: `feature/phase-219-local-wifi-sockets`.
- BSD01 and DWFeng BSD01 historical templates describe older ESP8266 units,
  but explicitly warn that newer revisions may use incompatible modules.
  Sources: <https://templates.blakadder.com/BSD01.html> and
  <https://templates.blakadder.com/dwfeng_BSD01.html>.
- The operator's exact revision, current firmware and authenticated local API
  are unknown. A MAC prefix is a clue, not proof of chipset or flashability.
- Decision: qualification blocked; no transport or replacement approved.
  Obtain exact label/revision and manufacturer protocol documentation before
  selecting a driver. Do not infer pump suitability from the maximum rating.
- Physical ON/OFF/readback, WAN-loss recovery, power recovery and the supervised
  24-hour safe-load test have not been performed. Mock tests cannot close them.
- Code prerequisites are tracked in subsequent device-auth, security, runtime,
  actuator-safety and reliability phases. No integration PR or push is authorized
  by merely creating this plan; the operator will push local branches separately.

The operator reports BSD01, AC 100-240 V, maximum 10 A. This label does not prove
chipset, firmware, Tuya/Tasmota/ESPHome compatibility, certification, motor-load
rating or a local API. Record exact brand/revision, region, manufacturer/app,
current firmware, published local protocol, available authentication, power-return
behavior, relay readback and any device-local auto-off capability.

- Start with an unloaded enclosed socket and documented, non-destructive checks.
- Do not assume firmware flashing is needed or supported. No opening energized
  mains hardware, ad hoc mains wiring, or serial-flashing instructions are part
  of this operator workflow. Any firmware-change proposal requires exact-device
  compatibility, a safe supported procedure and a separate explicit decision.
- If BSD01 lacks a suitable verified local interface, mark it unsupported and
  select one exact enclosed replacement with a documented local API. Do not
  claim support for a whole brand or all devices sharing a model label.
- Verify Pi-to-plug LAN reachability, stable address/identity and operation with
  WAN disabled but the LAN/router powered. The current Spectrum/eero topology
  must not be assumed to provide cross-subnet discovery or multicast forwarding.
- Record load suitability separately. A 10 A marking alone does not approve
  switching a pump, LED-driver inrush or compressor.

**Exit:** one model/firmware and one transport approved with evidence, or an
explicit blocked decision and replacement requirement. No blind flashing or
bulk purchases to make progress appear complete.

## WS1 - Extend the existing actuator path

Add the selected driver at `make_actuator_controller` and preserve existing GPIO,
relay-HAT and explicit simulation behavior. Model a real plug separately from
its owning Pi and validate the device/actuator mapping. Carry existing command
IDs, schedule/rule/program provenance and acknowledgement behavior through the
adapter; do not build another scheduling engine.

- Support absolute ON/OFF and state query; avoid non-idempotent toggle commands.
- Bound connect/read timeouts, retries and polling so an unreachable plug cannot
  block heartbeat, other actuators, queue processing or the shutdown path.
- Preserve command identity/deadline. Recheck expiry before retries; a timeout
  after a write is uncertain delivery, not permission to replay an old ON.
- HTTP 200 or MQTT PUBACK alone is not confirmed relay state. Require the selected
  protocol's correlated result/readback, or record failure/unknown honestly.
- Reconcile the socket's physical button/manual changes and reconnect state.
  Do not silently override manual OFF or automatically reassert old desired ON.
- Never substitute successful simulated state for a missing driver or failed I/O.

**Exit:** one adapter implements truthful command/state behavior and still works
through the same dispatch path used by dashboard actions, schedules and rules.

## WS2 - Configuration, credentials and operator visibility

Carry the driver and its validated endpoint/identity/capabilities through platform
wiring, API config export/sync, cache/reload and the existing wiring UI. Reject
unknown drivers and malformed or unapproved destinations rather than treating
them as GPIO. Restrict HTTP destinations and MQTT topics to the configured plug;
do not accept arbitrary command-supplied URLs or cross-farm device mappings.

The Pi keeps its per-device gr33n credential. Plug/broker credentials are separate,
least-privilege secrets stored privately on the edge; never send the farm API key
to a plug. Do not expose secrets in browser exports, configuration responses,
logs, screenshots, command events or PR artifacts. Define rotation and recovery.
For MQTT, require authenticated access, per-plug ACLs and transport protection
appropriate to the deployment; do not introduce an anonymous broker.

Show desired state, device-reported relay state, freshness and communication/auth
faults separately. A reported relay ON is not proof of pump flow. Preserve manual
override and document behavior after Pi/API/plug restarts. If API contracts change,
update both [OpenAPI files](../../openapi.yaml) and
[embedded OpenAPI](../../internal/openapiui/openapi.yaml), with their gate tests.

**Exit:** operator setup and status work through the existing platform, secrets
stay private, and invalid/foreign-device configurations are rejected.

## WS3 - Automated and failure tests

Reuse [Pi-client tests](../../pi_client/test_gr33n_client.py), existing command
contract tests and MQTT test helpers where applicable. Hardware-free tests must
mock actual driver I/O, not depend on a Raspberry Pi pin factory on the laptop.
Add narrowly scoped protocol fixtures in the existing test structure as needed.

Required coverage:

- ON/OFF/readback, invalid response, denied auth, stale/unknown state and timeouts.
- Duplicate, delayed, expired and out-of-order commands; uncertain write delivery;
  bounded retries; no duplicate success events or stale ON replay after restart.
- Manual socket-button changes, endpoint/IP change, loss of Wi-Fi, API outage,
  Pi process restart, socket power cycle and LAN recovery.
- Correct actuator/device ownership, cross-farm rejection, secret redaction and
  preserved command provenance through dashboard, schedule and rule paths.
- Existing GPIO, relay-HAT, heartbeat, cached config and explicit simulation
  regressions; no synthetic reading or old queue leaking into live history.
- If MQTT is chosen: broker restart, auth/ACL denial, stale retained state,
  reconnect subscription and QoS duplicate delivery. Never retain actuation
  commands or replay retained ON messages on subscribe/reconnect.

Use the established focused Python/UI/Go checks for touched surfaces and required
CI gates, including `make audit-openapi` when routes/contracts change. Mock success
does not satisfy the physical plug gate below.

## WS4 - Headless, offline operations

Extend existing scripts/runbooks for the EliteDesk and Pi rather than adding a
second deployment or farm-control system. Reuse
[server bootstrap](../../scripts/bootstrap-server.sh),
[server Compose](../../docker-compose.server.yml) and
[installation guidance](../../INSTALL.md). Enabled services and a working SSH
login are a starting point, not proof this workstream is complete.

- Provide read-only preflight/status/diagnostics for server/worker health, Pi
  heartbeat, plug state/freshness, disk/queue growth, config version and relevant
  logs. Redact secrets and preserve command IDs for support investigations.
- Provide supported SSH-run CLI/API workflows for device registration/assignment,
  validated configuration, supervised ON/OFF tests and the farm/zone/schedule/rule
  setup needed for this integration. Do not require browser sharing, manual SQL
  writes or vendor-phone-app commands for ordinary operation.
- Define non-browser authentication using supported API permissions and audit
  paths; do not forge tokens or bypass authorization through database access.
  Prompt for passwords/passphrases locally or use an approved private credential
  store. Keep secrets out of arguments, history, logs, chat and exports. Verify
  key/token rotation, rejected credentials and least-privilege access.
- Supply explicit config validation/apply, service restart, safe shutdown,
  versioned update/rollback and backup/restore procedures. Show the target farm
  and device, separate status from mutations and confirm live actuation or
  destructive operations. Non-interactive privilege escalation must fail clearly
  rather than hang for a hidden password prompt.
- For Wi-Fi deployments, save network profiles/credentials on the Pi and the
  selected devices using their supported mechanisms. A custom gr33n file on the
  router is not normally required; DHCP reservations and access-point settings
  are router-side configuration. Back up the relevant router/device settings
  privately and verify persistence instead of assuming they survive power loss.
- Verify stable LAN addresses/identities and edge-to-server/device routing for
  the chosen deployment. Spectrum/eero is this operator's current topology, not
  a platform requirement. Pin SSH host keys; never disable verification to work
  around an address change. Do not assume cross-subnet discovery works.
- Test Wi-Fi autoconnect where Wi-Fi is used, or wired-link recovery where
  Ethernet is used. In either topology, verify service boot enablement and
  recovery after clean Pi and server shutdown/power-on, router/access-point
  restart and different startup orders.
  Report safe degraded behavior when a dependency is unavailable; cached wiring
  and buffered telemetry do not prove schedules run while the server is down.
- Verify usable local time without public NTP. If the clock is untrusted, fault
  and block time-critical actuation rather than executing expired commands.
  Plan local time synchronization or qualified hardware clock support as needed.
- Back up and restore the database/uploads, private edge configuration and
  compatible software versions on an isolated target. Protect credentials in
  backups; verify rollback without stale command or old demo-queue replay.
  Prepare update/recovery artifacts before offline use instead of downloading
  runtime dependencies during automatic startup.
- Keep SSH/database/broker/plug endpoints off the public internet. If off-site
  administration is later required, qualify an authenticated VPN/overlay with
  access controls separately. It needs a working remote network path; the farm's
  control must not depend on that path or on router port forwarding.
- Retain physical recovery options for failed Wi-Fi/storage/boot, such as a
  monitor/keyboard, temporary Ethernet or recovery media. SSH cannot repair a
  host it cannot reach. Physical pairing, installation and calibration remain
  hands-on tasks even when routine administration is headless.

**Exit:** reproduce commissioning, diagnostics, backup/restore and rollback
through the documented SSH/CLI workflow without a desktop session on either
host. With a supervised low-risk test load, disconnect SSH sessions and power
down the laptop for an interval covering scheduled ON and OFF. Separately test
WAN loss and boot/recovery with WAN already disconnected while retaining LAN
power. Observe the actual load independently and inspect history after recovery;
do not use a real irrigation pump to establish these administration guarantees.

## WS5 - Real plug evidence, then PR

Keep production automation and pump control disabled during bench qualification.
Use one approved enclosed plug with a supervised, suitable low-risk test load;
do not begin with a pump, heater or compressor. Record firmware, topology, test
steps, timestamps, expected versus observed results, physical observations and
matching command IDs/events, without credentials or personal network secrets.

The implementation PR is opened **after all of these are demonstrated**:

- [ ] Qualified exact model/firmware and transport decision recorded.
- [ ] Dashboard, schedule and rule commands execute through the same Pi adapter.
- [ ] Actual load ON/OFF and socket readback observed, with truthful UI/history.
- [ ] Manual override and expiry/duplicate/reconnect tests pass on the real plug.
- [ ] WAN-disabled control works; Wi-Fi/API/plug/Pi failures have recorded outcomes.
- [ ] Clean Pi shutdown/power-on and socket power restoration tested; no stale ON replay.
- [ ] WS4 SSH/CLI commissioning, diagnostics, isolated restore and rollback pass
  without bypassing API authorization or exposing credentials.
- [ ] Scheduled ON/OFF works with SSH disconnected and the laptop powered down.
- [ ] Control and boot/recovery pass with WAN disconnected but LAN powered,
  without cloud authentication, public DNS/NTP or phone-mobile-data dependence.
- [ ] At least 24 hours of supervised bench operation without unexplained
  transitions; any failures investigated and the affected test/soak repeated.
- [ ] Automated tests and required CI gates pass; setup, rollback, supported
  hardware and known limitations documented with reproducible commands.

Keep the eventual integration PR limited to the qualified adapter and its
configuration, tests and documentation. Headless-operation tooling may be split
into focused prerequisite PRs after real-plug evidence is available; verify the
deployed revisions together and make dependency order explicit. Do not mix in
the currently uncommitted server/onboarding or unrelated Pi migration changes
without an explicit scope decision. Do not open
a PR now or mark BSD01 working without physical evidence. Link this plan and the
sanitized results in the implementation PR; all workstreams remain pending until
their evidence is available.

### Separate irrigation authorization gate

A working socket PR does not authorize unattended irrigation. Before attaching
the proposed water pump, qualify its supply, starting current, manufacturer
switching guidance, dry-run behavior, reservoir limits, plumbing/leak containment,
moisture sensor calibration/freshness and electrical protection. The sensor kit
and overall commissioning remain under Phase 218 or a separately scoped follow-on.

Specify a maximum run/volume and verify OFF after lost Wi-Fi, dead Pi and power
return. The Pi cannot turn off an unreachable socket: a Pi timeout or a software
OFF request is not an independent fail-safe. Require a verified device-local
auto-off/watchdog or suitable independent protection for unattended pumping;
otherwise keep pumping manual and supervised. Retain the broader Phase 218
appliance-safety and seven-day commissioning gates before live unattended use.