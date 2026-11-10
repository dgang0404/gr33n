---
name: Phase 218 - First live tent, Pi 4 and plug-in hardware
overview: >
  Deploy a dedicated mini PC for farm services and the operator's existing
  Pi 4 as an edge-only controller for a one-tent local-first POC, add a
  connector-based sensor kit and verified local smart-socket control, remove
  silent hardware simulation from live operation, and commission protected
  humidity and lighting control before expanding to three tents.
todos:
  - id: ws0-hardware-qualification
    content: "WS0: Qualify mini-PC server, Pi edge runtime, appliance labels, socket protocol and sensor kit; approve exact BOM"
    status: pending
  - id: ws1-live-hardware-truth
    content: "WS1: Explicit simulation only, missing-hardware faults, truthful command outcomes and stale-data protection"
    status: pending
  - id: ws2-plug-in-sensors
    content: "WS2: Grove ADC and SHT31 drivers, calibration, connector-based setup and disconnect tests"
    status: pending
  - id: ws3-local-sockets
    content: "WS3: One verified local socket adapter, pairing/state reconciliation, command expiry and fault tests"
    status: pending
  - id: ws4-appliance-safety
    content: "WS4: Humidity deadband, mutual exclusion, compressor protection and outage/restart policy"
    status: pending
  - id: ws5-light-control
    content: "WS5: Verified light on/off schedules; qualify dimming separately or explicitly defer it"
    status: pending
  - id: ws6-commission-and-scale
    content: "WS6: Supervised one-tent soak, backup restore and three-tent qualification; scope outdoor follow-on"
    status: pending
isProject: false
---

# Phase 218 - First live tent

**Status:** proposed, not implemented or hardware-validated.
**Assessment date:** 2026-09-17.
**Goal:** use a dedicated mini PC for the database and web services, and reuse
the operator's Pi 4 with 8 GB RAM (reported from its packaging) for edge control.
Plug in sensors and enclosed appliances without soldering, loose mains wiring,
or custom light cables.

## Recommendation

**Operator decision (2026-09-17): a dedicated HP EliteDesk or similar mini PC
hosts PostgreSQL/API/UI; the Pi 4 is edge-only.** This supersedes the earlier
all-on-Pi trial recommendation. The Pi's reported 8 GB RAM does not change that
separation. No replacement Pi is needed.

Target a refurbished **HP EliteDesk 800 G4/G5 Mini, Core i5, 32 GB RAM and
500 GB NVMe SSD**; 16 GB RAM is a budget starting point. This is a farm-services
server, not a local LLM inference specification. Hardware/runtime validation and
a measured soak test are still pending. One Pi is a plausible edge controller
for one tent and later three nearby tents, with the mini PC remaining the server.
Start with passive gravity watering, monitored soil moisture, independent climate
controls and manual light dimming. Enable gr33n appliance automation only after
the relevant safety gates below pass.

This is a software/hardware qualification plan, not an instruction to connect
untested mains appliances. Existing demo and relay tests are not certification.

**Operator clarification (2026-11-03):** this is one farm's POC, not gr33n's
mandatory hardware topology. The operator prefers qualified Wi-Fi sockets and
wireless sensors with cloud-hosted Guardian, rather than buying local LLM
hardware. Other farms may choose HAT/wired-first or mixed hardware and local,
cloud or no AI. The Grove/HAT shortlist below remains a candidate option, not a
required purchase or a fallback-only path. Core local control must not depend
on the operator's cloud AI connection.

## Owned hardware and unknowns

| Item | Evidence supplied | Decision / missing fact |
|------|-------------------|-------------------------|
| Farm server | Operator requests an EliteDesk or similar dedicated device | To purchase; verify exact model/spec, SSD health, firmware access and power adapter |
| Raspberry Pi | Operator reports Pi 4, 8 GB RAM from its box on 2026-09-17 | Edge-only controller; power supply, storage and runtime verification still pending |
| Vaiyi BSD01 sockets | Operator label: AC 100-240 V, maximum 10 A | Protocol, firmware, local API, regional certification, LED/motor ratings and restart state unverified; do not assume Tuya from the model name |
| VIVOSUN light | Photo label: VSFD4500, 450 W, 120-240 V, 4.2 A max; IN/OUT controller sockets and dimmer | On/off candidate after load checks; exact external dimming protocol/cable not established |
| Mars Hydro light | Photo label: TS-1000, 150 W +/-5%; driver appears MH-150MA-41B; DIM/EXT and CH1/CH2 controller | On/off candidate after load checks; confirm fixture revision and manufacturer-approved external controller |
| AC Infinity tent | Brand only | Tent itself needs no integration; ask whether a fan/UIS controller is present and which model |
| Humidifier / dehumidifier | Desired socket-controlled loads | Need exact models, nameplates, compressor rating where relevant, instructions permitting external switching, and auto-resume behavior |
| Gravity carrot irrigation | Intended purchase | Confirm product (e.g. Tropf-Blumat versus a different ceramic-wick kit), pot count/medium, head pressure, reservoir size and installation instructions |

The two lights total about 600 W nominally. That is **not** approval to put them
and climate equipment on one socket, power strip, or branch circuit. LED inrush,
compressor starting current, continuous loads and other circuit users matter.
The sockets' 10 A marking alone does not establish suitability for a motor load.

## What the project supports today

| Requirement | Current evidence | Gap / qualification |
|-------------|------------------|---------------------|
| Zones, histories, alerts, schedules and rule evaluation | [Pi integration](../pi-integration-guide.md), [rule worker](../../internal/automation/rules.go) | Suitable foundation; validate the actual installed loop |
| Soil moisture | [SensorReader](../../pi_client/gr33n_client.py#L855) reads ADS1115 voltage and applies a fixed moisture conversion | Not support for every ADC/HAT; calibrate for probe and medium; do not call a relative reading true volumetric water content |
| Air temperature/humidity | DHT22 backend and derived sensor calculations in the Pi client | Proposed SHT31 kit needs a driver and platform/UI configuration support |
| Plug-in HAT | [Sequent guide](../pi-sequent-hat-setup.md) and [actuator factory](../../pi_client/gr33n_client.py#L378) provide a relay-HAT path | Terminal-wired relay outputs are not a plug-and-play sensor/appliance kit; other Sequent cards listed in docs are not automatically supported |
| Smart sockets | Actuator factory selects GPIO, relay-HAT or simulation | No native BSD01/local smart-socket adapter found in this path; implement and verify one supported product/protocol |
| Light schedule | Queue dispatch and on/off actuator commands | No brightness driver in the Pi actuator path; a socket provides on/off, not dimming |
| Humidity automation | Rule predicates, rule-specific cooldowns and schedule preconditions | Per-rule cooldown is not a shared per-appliance minimum-off timer or humidifier/dehumidifier interlock |
| Offline operation | Cached wiring and a SQLite telemetry queue | Neither establishes independent edge scheduling or safe behavior on lost commands, process failure, or power loss |
| Gravity carrots | Mechanical system outside software | Monitor moisture/reservoir; no electronic watering actuator needed for the initial POC |
| MQTT equipment | [Telemetry bridge](../../pi_client/mqtt_telemetry_bridge.py) and [playbook](../mqtt-edge-operator-playbook.md) | Sensor ingestion is not a generic bidirectional smart-socket integration |
| Reservoirs and mixing later | Existing fertigation commands and [Phase 216](archive/phase_216_fertigation_circulation_loop.plan.md) | Physical pumps, meters, valves, dosing calibration and field safety remain site-specific qualification |

### Live-hardware blockers

- `SensorReader._read_raw` can return fixed mock values when a hardware backend
  is missing, or the source is unknown. An attractive graph is not proof of a
  working probe. Missing live hardware must be a visible fault, not invented data.
- `RelayHATActuatorController._set_relay` updates its software state if the I2C
  backend is unavailable. Existing [relay tests](../../pi_client/test_gr33n_client.py#L1413)
  exercise software state, not an observed physical load.
- The inspected actuator methods do not enforce shared compressor minimum-off
  time or climate-device mutual exclusion. These must apply to manual commands,
  schedules, rules and recovery, not just one rule's cooldown.
- Core farm software can be WAN-independent, but API availability, local Wi-Fi,
  power and endpoint behavior still matter. A cloud-only socket would add a WAN
  dependency that the current [connectivity matrix](../connectivity-requirements.md)
  does not promise to support.

## Mini-PC-plus-Pi parts shortlist

This is a **candidate BOM**, not an approved compatibility list. Buy one test
set after WS0 rather than three tents' worth of unqualified accessories.

| Qty | Item | Purchase condition |
|-----|------|--------------------|
| 1 | HP EliteDesk 800 G4/G5 Mini or comparable business mini PC | Core i5, 32 GB RAM recommended (16 GB budget), 500 GB NVMe SSD; dedicated farm server, not yet purchased |
| Existing | Pi 4, 8 GB (operator-reported packaging) | Reuse for edge software only; verify runtime during commissioning, no replacement Pi needed |
| 1 | Official Pi 4 USB-C 5.1 V / 3 A supply or verified equivalent | Do not reuse an arbitrary phone charger; validate SSD + HAT power budget |
| 1 if using SSD boot | 120-250 GB USB 3 SSD with a Pi-compatible enclosure/cable | Pi OS and edge queue only; larger existing SSD is fine, farm database stays on the mini PC; check USB power demand |
| 1 | High-endurance 32-64 GB microSD recovery card | Keep a known-good recovery OS; this is not the database backup |
| 1 | Ventilated Pi 4 case/cooling with HAT clearance | Mount dry, outside tent spray/condensation and above water; don't seal cooling vents |
| 2 | Ethernet cables and stable server/Pi LAN addresses | Connect both to the router/switch; Wi-Fi sockets still need reliable 2.4 GHz coverage near reflective tents |
| 1 candidate | Seeed Grove Base HAT for Raspberry Pi | Manufacturer lists Pi 4; 3.3 V ports, MCU ADC, not ADS1115; new gr33n ADC driver required |
| 1 candidate | Grove SHT31 temperature/humidity module with cable | 3.3 V compatible; gr33n driver required; mount near canopy away from mist/direct radiant heat |
| 2 candidates | Grove capacitive moisture probes with cables | Start in representative pots, one per pot if few pots; relative moisture only, keep electronics above insertion line and dry |
| As needed | Enclosed local-control smart sockets | One per independently controlled appliance; exact regional model/load approval before use; BSD01 reuse conditional |
| 1 set | Gravity carrot kit, covered opaque reservoir, filter/tubing and trays | Size to pot count and manufacturer's head/pressure limits; secure the elevated reservoir |
| 1 | Independent temperature/RH display and leak alarm | Cross-check readings; water detection must remain useful with the Pi off |
| Recommended | External UPS sized for mini PC, Pi, storage and network | Clean shutdown and recovery; not intended to power grow lights/compressors |

Manufacturer references checked for this assessment:
[Grove Base HAT](https://wiki.seeedstudio.com/Grove_Base_Hat_for_Raspberry_Pi/),
[SHT31](https://wiki.seeedstudio.com/Grove-TempAndHumi_Sensor-SHT31/), and
[capacitive moisture probe](https://wiki.seeedstudio.com/Grove-Capacitive_Moisture_Sensor-Corrosion-Resistant/).
The Base HAT has STM32/MM32 variants with different I2C addresses; record the
actual board revision. Vendor examples do not establish gr33n integration.

**Storage split:** the mini PC's internal SSD holds PostgreSQL, attachments and
farm services. The Pi's USB SSD holds only Pi OS, edge software, cached wiring
and the offline queue. A USB SSD remains compatible with the sensor-HAT plan
without using the GPIO header for storage. A high-endurance microSD is an
edge-only alternative, but the operator's USB SSD preference is retained.

Verify Pi 4 USB boot firmware and boot order. Keep the microSD as a recovery
option; do not assume inserting it overrides SSD boot priority. Shut down before
changing boot media. Back up the server database/attachments and configuration
to another device and test restoration. If Pi USB bus power is insufficient,
select a supported powered storage solution rather than improvising power wiring.

### Selected split deployment

| Machine | Runs | Does not run |
|---------|------|--------------|
| EliteDesk / equivalent mini PC | PostgreSQL with required extensions, API, automation worker, built frontend served by nginx/Caddy, attachment storage and backup jobs | HAT sensor wiring; local LLM inference in the initial deployment |
| Existing Pi 4, 8 GB | Pi edge client, HAT sensor drivers, actuator command execution, cached wiring and offline queue | PostgreSQL, frontend server or Guardian inference |
| Phone / laptop | Browser displaying the frontend served by the mini PC | Required always-on farm services |

```text
Phone / laptop browser --> Mini PC: frontend + API + worker + PostgreSQL
                                      ^
                                      | LAN HTTP(S)
                                      v
                              Pi 4: edge client + HAT
                                      |
                              Sensors / qualified controls
```

Use supported x86-64 Linux on the mini PC and 64-bit Pi OS on the edge unit.
Set `AI_ENABLED=false` initially; serve a built static frontend instead of a
Vite development server. Validate [db/Dockerfile](../../db/Dockerfile) and all
required PostgreSQL extensions on the mini PC; ARM64 database builds are not
required for this topology. Test the Pi's ARM64 hardware dependencies separately.

Both machines use wired Ethernet to the local router/switch with stable names
or DHCP reservations. Configure the Pi's API endpoint and browser frontend API
URL for the server, not the Pi or browser's `localhost`; a same-origin reverse
proxy can simplify browser access. Keep the database private to the server.
The server, Pi and network need uptime: offline buffering does not keep server
schedules running if the mini PC fails. Exercise WS4 outage guards explicitly.

**Mini-PC shopping checks:** example CPUs are i5-8500T in an 800 G4 Mini or
i5-9500T in an 800 G5 Mini; verify the listing rather than assuming every model
has that CPU. Comparable Lenovo ThinkCentre Tiny or Dell OptiPlex Micro units
are alternatives. Check RAM capacity/slots, actual NVMe storage, SSD health,
included correct power adapter, gigabit Ethernet, cooling condition, firmware
access without an unknown password, and power-loss recovery settings. A warranty
or return period is valuable for a refurbished unit. Consider 1 TB storage for
photo/history headroom; an i7 or discrete GPU is not needed for this initial role.

Guardian can use a separate LAN inference host later; farm controls must not
depend on an LLM or a WAN connection. Reuse the mini PC as the central server
when expanding to three tents, adding edge nodes when reach or reliability needs
require them rather than moving the database back to a Pi.

## Workstreams and acceptance

### WS0 - Qualify the exact equipment

**Recorded:** Pi 4, 8 GB RAM, based on the operator's packaging report. This
resolves the model/RAM planning question; checking the running unit can wait
until setup. WS0 remains pending: labels alone do not establish socket behavior,
appliance safety, or a working mini-PC-server/Pi-edge deployment.

Record server model/CPU/RAM/storage/OS, Pi runtime, HAT revision, sensor connectors/lengths, appliance labels,
socket app/protocol/firmware and country/mains voltage. Obtain manufacturer
documentation for light controller compatibility and external appliance power
switching. Confirm certification and load suitability without opening sockets.

For BSD01, test an unloaded socket's documented local interface first. A phone
app working online is not proof of local control. Do not require firmware
flashing, device opening, or secret extraction as the operator's setup path.
If it cannot meet the local-control/load requirements, select one enclosed
documented-local-API product (e.g. an appropriate regional Shelly plug model)
for implementation, not a promise that any plug from that brand is supported.

**Exit:** approved exact BOM, safe appliance behavior, and a working mini-PC
server plus Pi edge trial over the LAN. Unverified BSD01 devices stay excluded
from crop-critical control. No bulk hardware purchase before this gate.

### WS1 - Live hardware must tell the truth

Make simulation explicitly opt-in and visibly separate from live farm data.
Reject unknown sources/drivers; handle missing libraries, unplugged sensors and
I/O failures as faults. Prevent unavailable hardware from producing successful
command acknowledgments. Distinguish desired relay state, device-reported state,
and actual appliance operation; a socket reporting ON is not proof a humidifier
resumed or a pump moved water. Reject invalid/stale readings in control paths.

Reuse the existing Pi tests and API queue contracts. Add regressions for absent
hardware, unknown drivers, sensor disconnection, write failure, uncertain state,
reboot and deliberate simulation. Verify HAT protocol against the exact vendor
revision before marking any relay board supported.

**Exit:** unavailable sensors never emit invented live readings; unavailable
actuators never appear confirmed; explicit simulation tests still work.

### WS2 - Plug-in sensor kit

Implement the chosen Grove ADC and SHT31 backends using maintained libraries.
Extend platform wiring validation, Pi config export/sync, driver dependencies
and UI together. Provide named ports and sensor presets so the operator chooses
"A0 moisture" or "I2C air sensor", not voltages and GPIO numbers.

Store raw values and calibration metadata. Calibrate each moisture probe in the
actual medium using dry/wet reference conditions; label the result a relative
moisture scale unless independently calibrated to volumetric water content.
Use it to detect trends and failures, not directly equate it to a carrot's
mechanical soil-tension setpoint. Compare air readings with an independent meter.

**Exit:** sensor-to-dashboard round trip, unplug/reconnect, calibration persistence
and config reload verified on the actual Pi 4. No fabricated readings on failure.

### WS3 - One local smart-socket adapter

**Focused execution plan:** [Phase 219 - Local Wi-Fi socket integration](phase_219_local_wifi_socket_integration.plan.md)
owns the socket protocol decision, adapter implementation, physical bench tests
and implementation PR gate. This workstream remains pending until that evidence
passes; a working socket alone does not satisfy WS4 appliance safety or WS6
live-tent commissioning.

Extend the existing actuator dispatch rather than creating a second control
system. Add explicit capabilities, local endpoint/auth configuration, state
query, timeouts, bounded retries, command identity/expiry, and reconciliation
after reconnect. Keep credentials out of exported UI payloads and logs. Preserve
manual control and physical override. Update API specifications if contracts change.

Test one approved socket model end to end: on/off/readback, denied auth, manual
button use, stale commands, connection loss, device reboot, API outage and WAN
disconnection. Do not replay an old ON command after a light's off period or a
climate safety stop. If MQTT is selected, implement outbound command/ack handling;
the existing telemetry bridge alone is not sufficient.

**Exit:** dashboard, rules and schedules control the same adapter; unknown state
is shown honestly; operation after commissioning does not require vendor cloud.

### WS4 - Climate safety and outage policy

Implement one climate policy per controlled space with separate on/off thresholds
(hysteresis), mutually exclusive humidify/dehumidify requests, sensor freshness,
and per-appliance minimum-off/minimum-on behavior consistent with manufacturer
instructions. Safety OFF overrides ordinary minimum-on logic. Compressor restart
delay must survive restart or default conservatively when prior state is unknown.
Manual commands, rules, schedules and queued commands must respect the same limits.

Choose an explicit seasonal mode and safe setpoints for the crop. Verify humidifier
empty-tank protection and dehumidifier drainage/auto-resume. Prefer built-in appliance
humidistats or a certified standalone controller until software protection passes.
Avoid frequent compressor power cycling; use an approved control interface where
the manufacturer requires one instead of switching mains supply.

Document per-load behavior for lost WAN, lost Wi-Fi, lost API, dead Pi and power
return. Implement required local timers/guards in a component that can actually
enforce them during those failures, or require independent hardware protection.
The Pi cannot send OFF to an unreachable socket. A UPS alone is not a fail-safe.
Keep ventilation on an independent suitable controller; do not assume an AC
Infinity UIS integration exists or let two controllers compete for one load.

**Exit:** fault-injection tests show no rapid compressor restarts, simultaneous
humidify/dehumidify operation, or control from stale/simulated data. Any unenforceable
safety behavior blocks unattended operation rather than being hidden in a warning.

### WS5 - Lighting and optional dimming

First qualify on/off schedules with the physical dimmers set manually. Verify
off-period recovery, clock/timezone, retained socket state and loss-of-network
behavior. Maintain a validated standalone timer fallback during commissioning.

Treat external dimming as a separate purchase/implementation gate. Obtain the
manufacturer-approved controller/cable for each fixture revision. RJ-style
connectors are **not Ethernet**, and identical connectors do not imply matching
pinouts, voltage, polarity or protocol. Do not connect them to a router, Pi GPIO,
each other across brands, or a generic 0-10 V output based only on these photos.
Do not dim these lights by switching a normal smart socket rapidly, using a
household AC dimmer, or assuming a generic SSR provides compatible dimming.

If a verified plug-in local dimming interface exists, add `brightness_percent`
capability, clamping, ramp limits, persistence and on/off coordination throughout
API/UI/edge. Determine whether zero means minimum or off on the actual driver;
do not confuse the setting with measured light output. Otherwise explicitly
defer software dimming and use the fixture knob or approved standalone controller.

**Exit:** safe scheduled on/off for each light; dimming either independently
hardware-tested with approved cables or clearly recorded as deferred.

### WS6 - Commission, then scale

1. Set up gravity watering to the kit manufacturer's height/pressure guidance.
   Prime/adjust carrots, use clean filtered water, check each pot and inspect for
   leaks/dry-out. A limited reservoir and spill containment reduce flood exposure;
   no automatic mains-water refill initially. Check nutrient/clog compatibility
   before putting mixes through narrow lines. A dry pot can indicate an empty
   reservoir, blocked tube, or incorrectly adjusted carrot, not a software fault.
2. Cross-check real sensor readings and test controls with safe test loads before
   connecting approved appliances. Keep mains sockets dry/elevated, use drip loops
   and locally appropriate RCD/GFCI protection. Have a qualified electrician assess
   branch circuits/load ratings as needed; no bare relay-HAT mains project.
3. Complete at least seven consecutive days of supervised operation covering
   lights on/off, wet/dry observations, RH changes, restarts and planned outages.
   Separately exercise both seasonal humidity modes without harmful crop excursions.
   Record missed commands, freshness, memory/swap, CPU/temperature, storage growth,
   under-voltage events and restore/recovery results. This is a commissioning gate,
   not proof of long-term production reliability.
4. Add tents two and three as separate zones only after one passes. Reuse the Pi
   if compute, local network and physical sensor reach pass the three-tent soak.
   Address identical I2C sensor addresses using a qualified mux or additional nodes;
   do not run unqualified long I2C/Grove cables across rooms. Model room-shared climate
   equipment once, with explicit ownership, not conflicting per-tent rules.
5. For nearly an acre outdoors, keep this platform but plan weatherproof distributed
   nodes/gateway coverage and protected field wiring. Evaluate RS485 or LoRaWAN for
   telemetry based on distances/power; neither is automatically a safe valve command
  channel. The mini PC remains the central server with distributed field nodes;
  do not stretch indoor HAT wiring over the site or treat the server as the only
  failure protection.
6. Scope a separate outdoor follow-on before buying pumps: water source/head/flow,
   irrigation zones, filter/backflow protection, reservoir level/overflow, flow/leak
   sensing, normally closed valves where appropriate, dry-run protection, independent
   pump timeout and manual isolation. Reuse existing fertigation/mixing primitives
   with calibrated dosing, safe chemical separation and EC/pH instruments; do not
   present current software primitives as a commissioned mixing installation.

**Close Phase 218 when:** WS0-WS4 pass on the approved one-tent kit, WS5 has a
documented dimming decision, and WS6's one-tent record/restore and three-tent
expansion checklist exist. Outdoor build-out is not a closure requirement.

## Validation and documentation when implementing

- Extend [Pi tests](../../pi_client/test_gr33n_client.py), automation tests and
  existing UI wiring/control tests for each changed behavior; retain simulation
  coverage explicitly rather than relying on absent hardware to enable it.
- Test API/export/edge capability agreement and configuration reload; update both
  OpenAPI copies for contract changes and run the applicable repository gates.
- Capture hardware-in-the-loop results for exact product/firmware/OS revisions.
  Software mocks cannot approve electrical ratings or establish physical behavior.
- Update hardware/setup/connectivity docs to distinguish supported adapters from
  illustrative HAT capabilities. Publish the qualified BOM and labelled port guide.

## Information needed from the operator

- Country/mains voltage; mini-PC purchase budget or candidate listing; Pi power
  supply and storage details. Pi 4 / 8 GB is already recorded from the box; no
  additional model/RAM evidence is needed for planning. The separate server is
  the selected topology, not a fallback.
- Socket app name and full label/manual (no passwords, pairing codes or keys).
- Humidifier/dehumidifier models and full electrical labels; whether they resume
  operation after a normal power interruption according to their instructions.
- AC Infinity controller/fan model, if present; pots/medium/tent sizes and distances.
- Exact carrot kit or link; approximate budget; whether manual dimming is acceptable
  for the first POC while approved interfaces are investigated.