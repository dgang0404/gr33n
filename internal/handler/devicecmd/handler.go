// Package devicecmd implements the Phase 39 WS1 device command queue API.
//
// Routes (registered in cmd/api/routes.go):
//
//	POST   /devices/{id}/commands           — enqueue (JWT operator or Pi-key; requires farm operate)
//	GET    /devices/{id}/commands/next      — Pi-key: dequeue head (marks in_progress)
//	POST   /devices/{id}/commands/{cid}/ack — Pi-key: complete or fail a command this device claimed
//	GET    /devices/{id}/commands           — JWT operator: list with optional ?status= filter
package devicecmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "gr33n-api/internal/db"
	"gr33n-api/internal/devicecommand"
	"gr33n-api/internal/farmauthz"
	acthandler "gr33n-api/internal/handler/actuator"
	"gr33n-api/internal/httputil"
	commontypes "gr33n-api/internal/platform/commontypes"
	"gr33n-api/internal/systemlog"
)

// Handler holds the query layer.
type Handler struct {
	q db.Querier
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{q: db.New(pool)}
}

func NewHandlerWithQuerier(q db.Querier) *Handler {
	return &Handler{q: q}
}

// POST /devices/{id}/commands
// Body: { "command_type": "pulse"|"actuator", "actuator_id": N, "command": "on",
//
//	"duration_seconds": N?, "reason": "..." }
//
// Also accepts "command_type": "mix_batch" with a full MixPlan payload (Phase 39 WS3).
func (h *Handler) Enqueue(w http.ResponseWriter, r *http.Request) {
	deviceID, err := httputil.PathID(r.URL.Path, 2)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid device id")
		return
	}

	ctx := r.Context()
	device, err := h.q.GetDeviceByID(ctx, deviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "device not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "failed to load device")
		return
	}
	if !farmauthz.RequireFarmOperate(w, r, h.q, device.FarmID) {
		return
	}

	var body struct {
		CommandType     string          `json:"command_type"`
		ActuatorID      *int64          `json:"actuator_id"`
		Command         string          `json:"command"`
		DurationSeconds *int            `json:"duration_seconds"`
		Reason          string          `json:"reason"`
		Payload         json.RawMessage `json:"payload"` // mix_batch: pass the full MixPlan here
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cmdType := strings.TrimSpace(body.CommandType)
	if cmdType == "" {
		cmdType = "actuator"
	}
	switch cmdType {
	case "actuator", "pulse", "mix_batch":
	default:
		httputil.WriteError(w, http.StatusBadRequest,
			fmt.Sprintf("command_type must be actuator, pulse, or mix_batch; got %q", cmdType))
		return
	}

	// For actuator / pulse commands, build the payload from the simple fields.
	// For mix_batch the caller supplies the full payload JSON.
	var payload json.RawMessage
	var actuatorIDPtr *int64

	switch cmdType {
	case "actuator", "pulse":
		if body.ActuatorID == nil {
			httputil.WriteError(w, http.StatusBadRequest, "actuator_id is required for command_type actuator or pulse")
			return
		}
		command := acthandler.NormalizeCommand(body.Command)
		if command == "" {
			httputil.WriteError(w, http.StatusBadRequest, "command is required")
			return
		}
		actuator, err := h.q.GetActuatorByID(ctx, *body.ActuatorID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				httputil.WriteError(w, http.StatusBadRequest, "actuator not found")
				return
			}
			httputil.WriteError(w, http.StatusInternalServerError, "failed to load actuator")
			return
		}
		if actuator.DeviceID == nil || *actuator.DeviceID != deviceID {
			httputil.WriteError(w, http.StatusBadRequest, "actuator is not bound to this device")
			return
		}
		if !acthandler.CommandAllowed(actuator.ActuatorType, command) {
			httputil.WriteError(w, http.StatusBadRequest,
				fmt.Sprintf("command %q is not valid for actuator_type %q; valid: %v",
					command, actuator.ActuatorType, acthandler.ValidCommands(actuator.ActuatorType)))
			return
		}
		if cmdType == "pulse" {
			if err := acthandler.ValidatePulseDuration(actuator.ActuatorType, body.DurationSeconds); err != nil {
				httputil.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
		}
		m := map[string]any{
			"actuator_id": *body.ActuatorID,
			"command":     command,
			"source":      "operator",
		}
		if body.Reason != "" {
			m["reason"] = body.Reason
		}
		if body.DurationSeconds != nil && *body.DurationSeconds > 0 {
			m["duration_seconds"] = *body.DurationSeconds
		}
		payload, _ = json.Marshal(m)
		actuatorIDPtr = body.ActuatorID

	case "mix_batch":
		if len(body.Payload) == 0 || string(body.Payload) == "null" {
			httputil.WriteError(w, http.StatusBadRequest, "payload is required for command_type mix_batch")
			return
		}
		payload = body.Payload
	}

	cmd, err := h.q.EnqueueDeviceCommand(ctx, db.EnqueueDeviceCommandParams{
		DeviceID:    deviceID,
		FarmID:      device.FarmID,
		CommandType: cmdType,
		Payload:     payload,
		Source:      "operator",
		ActuatorID:  actuatorIDPtr,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "failed to enqueue command")
		return
	}

	// Backward compat: mirror head payload on devices.config.pending_command.
	// Old Pi clients (pre-39) still pick this up. Remove in a future release.
	_ = h.q.SetDevicePendingCommand(ctx, db.SetDevicePendingCommandParams{
		ID:      deviceID,
		Column2: payload,
	})

	httputil.WriteJSON(w, http.StatusAccepted, cmd)
}

// GET /devices/{id}/commands/next
// Pi-key: atomically claims the oldest pending command (sets in_progress).
// Returns 204 when the queue is empty.
func (h *Handler) Next(w http.ResponseWriter, r *http.Request) {
	deviceID, err := httputil.PathID(r.URL.Path, 2)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid device id")
		return
	}

	ctx := r.Context()
	device, err := h.q.GetDeviceByID(ctx, deviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "device not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "failed to load device")
		return
	}
	if !farmauthz.RequirePiEdgeDeviceScope(w, r, device.ID) {
		return
	}

	// The edge client must not run the legacy pending_command mirror: every
	// command source is queued and terminal states clear that mirror.
	w.Header().Set(devicecommand.QueueCapabilityHeader, devicecommand.QueueCapabilityValue)

	// Close out undeliverable commands first; the claim below also refuses
	// anything past its deadline, so a failed sweep cannot cause a stale run.
	if _, _, err := devicecommand.Reap(ctx, h.q, &deviceID); err != nil {
		slog.Warn("device command expiry sweep failed", "device_id", deviceID, "err", err)
	}

	cmd, err := h.q.GetNextDeviceCommand(ctx, db.GetNextDeviceCommandParams{
		DeviceID: deviceID, TtlSeconds: devicecommand.TTLSeconds(),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Queue is empty — 204 No Content so Pi knows to stop polling until next tick.
			w.WriteHeader(http.StatusNoContent)
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "failed to dequeue command")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cmd)
}

// POST /devices/{id}/commands/{cid}/ack
// Pi-key: mark command completed or failed, with optional result payload.
// Body: { "status": "completed"|"failed", "result": {...}? }
func (h *Handler) Ack(w http.ResponseWriter, r *http.Request) {
	deviceID, err := httputil.PathID(r.URL.Path, 2)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid device id")
		return
	}
	cmdID, err := httputil.PathID(r.URL.Path, 4)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid command id")
		return
	}

	var body struct {
		Status string          `json:"status"`
		Result json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if body.Status != "completed" && body.Status != "failed" {
		httputil.WriteError(w, http.StatusBadRequest, "status must be completed or failed")
		return
	}

	ctx := r.Context()
	device, err := h.q.GetDeviceByID(ctx, deviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "device not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "failed to load device")
		return
	}
	if !farmauthz.RequirePiEdgeDeviceScope(w, r, device.ID) {
		return
	}

	result := body.Result
	if len(result) == 0 {
		result = json.RawMessage(`{}`)
	}

	cmd, err := h.q.AckDeviceCommand(ctx, db.AckDeviceCommandParams{
		ID:       cmdID,
		DeviceID: deviceID,
		Status:   body.Status,
		Result:   result,
	})
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusInternalServerError, "failed to ack command")
			return
		}
		// Not claimed by this device right now. A repeated acknowledgement with
		// the recorded outcome is a safe replay; anything else is refused
		// without touching the command.
		existing, lookupErr := h.q.GetDeviceCommandForDevice(ctx, db.GetDeviceCommandForDeviceParams{
			ID: cmdID, DeviceID: deviceID,
		})
		switch {
		case errors.Is(lookupErr, pgx.ErrNoRows):
			httputil.WriteError(w, http.StatusNotFound, "command not found for this device")
		case lookupErr != nil:
			httputil.WriteError(w, http.StatusInternalServerError, "failed to ack command")
		case existing.Status == body.Status:
			httputil.WriteJSON(w, http.StatusOK, existing)
		default:
			httputil.WriteError(w, http.StatusConflict,
				fmt.Sprintf("command is %s and cannot be acknowledged as %s", existing.Status, body.Status))
		}
		return
	}

	// Any acknowledged outcome ends the command: clear the legacy
	// pending_command mirror so no client runs it again. Only a completed
	// command updates current_state_text (ZoneHardwarePanel, ActuatorCard) —
	// the Pi client never PATCHes /actuators/{id}/state itself.
	devicecommand.ClearMirror(ctx, h.q, cmd.ID)
	if body.Status == "completed" {
		h.syncActuatorState(ctx, cmd)
	}
	if body.Status == "failed" {
		systemlog.Submit(ctx, h.q, systemlog.FarmIDPtr(device.FarmID), commontypes.LogLevelWarning,
			"device_command", fmt.Sprintf("Device command %d failed on device %q", cmdID, device.Name),
			map[string]any{"device_id": deviceID, "command_id": cmdID, "result": body.Result})
	}

	httputil.WriteJSON(w, http.StatusOK, cmd)
}

// syncActuatorState reflects a completed actuator/pulse command's on/off
// intent onto gr33ncore.actuators.current_state_text. Pulse "off" reverts are
// timed locally by the Pi client with no second ack, so a pulse's state stays
// "online" in the DB until the next explicit command — acceptable for now
// (matches the existing simulation-mode ceiling noted in automation/worker.go).
func (h *Handler) syncActuatorState(ctx context.Context, cmd db.Gr33ncoreDeviceCommand) {
	if cmd.ActuatorID == nil || (cmd.CommandType != "actuator" && cmd.CommandType != "pulse") {
		return
	}
	var payload struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal(cmd.Payload, &payload); err != nil {
		return
	}
	var stateText, numericStr string
	switch acthandler.NormalizeCommand(payload.Command) {
	case "on":
		stateText, numericStr = "online", "1"
	case "off":
		stateText, numericStr = "offline", "0"
	default:
		return
	}
	var numeric pgtype.Numeric
	if err := numeric.Scan(numericStr); err != nil {
		return
	}
	_, _ = h.q.UpdateActuatorState(ctx, db.UpdateActuatorStateParams{
		ID:                  *cmd.ActuatorID,
		CurrentStateNumeric: numeric,
		CurrentStateText:    &stateText,
	})
}

// GET /devices/{id}/commands
// JWT operator: list commands for a device; optional ?status= filter.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	deviceID, err := httputil.PathID(r.URL.Path, 2)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid device id")
		return
	}

	ctx := r.Context()
	device, err := h.q.GetDeviceByID(ctx, deviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "device not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "failed to load device")
		return
	}
	if !farmauthz.RequireFarmMember(w, r, h.q, device.FarmID) {
		return
	}

	var statusFilter *string
	if s := r.URL.Query().Get("status"); s != "" {
		statusFilter = &s
	}
	statusVal := ""
	if statusFilter != nil {
		statusVal = *statusFilter
	}
	cmds, err := h.q.ListDeviceCommands(ctx, db.ListDeviceCommandsParams{
		DeviceID: deviceID,
		Column2:  statusVal,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "failed to list commands")
		return
	}
	if cmds == nil {
		cmds = []db.Gr33ncoreDeviceCommand{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"device_id": deviceID,
		"commands":  cmds,
	})
}

// POST /devices/{id}/commands/{cid}/cancel
// JWT operator: cancel a pending command.
func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	deviceID, err := httputil.PathID(r.URL.Path, 2)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid device id")
		return
	}
	cmdID, err := httputil.PathID(r.URL.Path, 4)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid command id")
		return
	}

	ctx := r.Context()
	device, err := h.q.GetDeviceByID(ctx, deviceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "device not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "failed to load device")
		return
	}
	if !farmauthz.RequireFarmOperate(w, r, h.q, device.FarmID) {
		return
	}

	cmd, err := h.q.CancelDeviceCommand(ctx, db.CancelDeviceCommandParams{ID: cmdID, DeviceID: deviceID})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "command not found or not pending")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "failed to cancel command")
		return
	}
	// A cancelled command must not survive in the legacy pending_command mirror.
	devicecommand.ClearMirror(ctx, h.q, cmd.ID)
	httputil.WriteJSON(w, http.StatusOK, cmd)
}
