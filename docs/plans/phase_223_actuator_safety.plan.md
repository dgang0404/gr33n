---
name: Phase 223 - Actuator dispatch and safety
overview: Establish fail-closed hardware selection and device ownership before adding a qualified socket driver.
todos:
  - id: ws0-fail-closed-dispatch
    content: Reject unknown drivers and actuator IDs belonging to another queue device
    status: completed
  - id: ws1-controller-heartbeat
    content: Preserve controller-only heartbeat and offline status with no attached actuators
    status: completed
  - id: ws2-driver-boundary
    content: Extract the smallest tested driver interface after selecting a documented socket protocol
    status: pending
  - id: ws3-command-safety
    content: Verify expiry, idempotency, uncertain delivery, manual override and restart reconciliation
    status: pending
  - id: ws4-physical-failsafes
    content: Qualify device-local auto-off and appliance-specific independent protections
    status: pending
isProject: false
---

# Phase 223 - Actuator dispatch and safety

**Status:** in progress; software guards verified, hardware qualification blocked.
**Branch:** `feature/phase-223-actuator-safety`, based on Phase 222.

## Implemented and checked

The existing factory now rejects unsupported drivers before hardware or simulated
controllers can be created. A misspelled or unimplemented Wi-Fi driver must not
silently become GPIO or simulated success. Existing GPIO, relay-HAT and explicit
simulation remain the supported paths.

Missing GPIO hardware now requires explicit simulation instead of a stub-backed
production controller. A missing relay-HAT bus raises an error rather than
reporting a successful relay change.

Payload-selected actuators must belong to the device whose queue is being
drained. Controllers without attached actuators still report heartbeat/offline
status, with deduplicated IDs. The heartbeat fix incorporates the earlier Pi
migration work without changing its isolated queues or production configuration.

Hardware-free regressions mock actual constructors. Driver rejection reproduced
before the fix and passes afterward; device ownership and controller-only status
tests pass. The full existing Pi-client suite passes 101 tests with committed
hardware mocks; existing mock-server socket-cleanup warnings remain. No mains
load was switched and no new firmware was installed.

## Architecture and physical gates

Retain one queue consumer and the modular monolith; do not introduce a parallel
scheduler, broker or transport abstraction without a qualified protocol. A small
driver module/interface should follow the actual Phase 219 selection, preserving
command IDs, provenance, deadlines and truthful unknown outcomes. Review the
legacy pending-command path and define a compatible deprecation/rollback policy.

Plain ON, timed pulses, concurrent pulses and process/network loss need separate
safety evidence. A Pi timer is not an independent pump shutoff. Lost-network
auto-off, manual OFF preservation, power-return policy, current/inrush ratings,
flow/dry-run/leak protections and calibration remain mandatory physical gates.
Do not call this phase safe for unattended irrigation or complete based on mocks.