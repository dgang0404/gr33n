// Package devicecommand holds the delivery-deadline policy for the edge
// command queue. A queued command that cannot be delivered or confirmed in
// time gets a truthful terminal state instead of being replayed later.
package devicecommand

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	db "gr33n-api/internal/db"
	commontypes "gr33n-api/internal/platform/commontypes"
	"gr33n-api/internal/systemlog"
)

const (
	// QueueCapabilityHeader tells edge clients that every command source is
	// queued and terminal states clear the legacy pending_command mirror, so
	// the client must not execute that mirror as a fallback.
	QueueCapabilityHeader = "X-Gr33n-Command-Queue"
	QueueCapabilityValue  = "2"

	defaultTTLSeconds        = 900
	defaultAckTimeoutSeconds = 1800
)

// TTLSeconds is how long a pending command stays deliverable
// (DEVICE_COMMAND_TTL_SECONDS). Zero disables the deadline.
func TTLSeconds() int64 {
	return secondsFromEnv("DEVICE_COMMAND_TTL_SECONDS", defaultTTLSeconds)
}

// AckTimeoutSeconds is how long a claimed command may stay unacknowledged
// before its outcome is recorded as unknown
// (DEVICE_COMMAND_ACK_TIMEOUT_SECONDS). Zero disables the check.
func AckTimeoutSeconds() int64 {
	return secondsFromEnv("DEVICE_COMMAND_ACK_TIMEOUT_SECONDS", defaultAckTimeoutSeconds)
}

func secondsFromEnv(name string, fallback int64) int64 {
	value, err := strconv.ParseInt(strings.TrimSpace(os.Getenv(name)), 10, 64)
	if err != nil || value < 0 {
		return fallback
	}
	return value
}

// Reap closes out commands that can no longer be delivered (expired) and,
// when deviceID is nil, claimed commands that were never acknowledged
// (unknown). Neither is re-queued. The legacy pending_command mirror is
// cleared for affected devices so older clients cannot run an expired command.
func Reap(ctx context.Context, q db.Querier, deviceID *int64) (expired, unknown int, err error) {
	if ttl := TTLSeconds(); ttl > 0 {
		rows, expireErr := q.ExpireStaleDeviceCommands(ctx, db.ExpireStaleDeviceCommandsParams{
			DeviceID: deviceID, TtlSeconds: ttl,
		})
		if expireErr != nil {
			return 0, 0, expireErr
		}
		expired = len(rows)
		report(ctx, q, rows, "expired without being claimed from the queue")
	}
	if timeout := AckTimeoutSeconds(); timeout > 0 && deviceID == nil {
		rows, unknownErr := q.MarkUnacknowledgedDeviceCommandsUnknown(ctx, timeout)
		if unknownErr != nil {
			return expired, 0, unknownErr
		}
		unknown = len(rows)
		report(ctx, q, rows, "was claimed but never acknowledged; outcome unknown")
	}
	return expired, unknown, nil
}

func report(ctx context.Context, q db.Querier, rows []db.Gr33ncoreDeviceCommand, outcome string) {
	for _, row := range rows {
		ClearMirror(ctx, q, row.ID)
		systemlog.Submit(ctx, q, systemlog.FarmIDPtr(row.FarmID), commontypes.LogLevelWarning,
			"device_command", fmt.Sprintf("Device command %d %s", row.ID, outcome),
			map[string]any{
				"device_id": row.DeviceID, "command_id": row.ID, "command_type": row.CommandType,
				"source": row.Source, "status": row.Status, "actuator_id": row.ActuatorID,
			})
	}

}

func ClearMirror(ctx context.Context, q db.Querier, commandID int64) {
	if err := q.ClearTerminalCommandMirror(ctx, commandID); err != nil {
		slog.Warn("failed to clear legacy command mirror", "command_id", commandID, "err", err)
	}
}
