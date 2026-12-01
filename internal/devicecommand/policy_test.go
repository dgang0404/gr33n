package devicecommand

import (
	"context"
	"errors"
	"testing"

	db "gr33n-api/internal/db"
)

type fakeStore struct {
	db.Querier
	expireArg     *db.ExpireStaleDeviceCommandsParams
	expired       []db.Gr33ncoreDeviceCommand
	expireErr     error
	unknownCalled bool
	unknown       []db.Gr33ncoreDeviceCommand
	cleared       []int64
	logs          int
}

func (f *fakeStore) ExpireStaleDeviceCommands(_ context.Context, arg db.ExpireStaleDeviceCommandsParams) ([]db.Gr33ncoreDeviceCommand, error) {
	f.expireArg = &arg
	return f.expired, f.expireErr
}

func (f *fakeStore) MarkUnacknowledgedDeviceCommandsUnknown(context.Context, int64) ([]db.Gr33ncoreDeviceCommand, error) {
	f.unknownCalled = true
	return f.unknown, nil
}

func (f *fakeStore) ClearTerminalCommandMirror(_ context.Context, id int64) error {
	f.cleared = append(f.cleared, id)
	return nil
}

func (f *fakeStore) InsertSystemLog(context.Context, db.InsertSystemLogParams) error {
	f.logs++
	return nil
}

func TestPolicyDefaultsAndOverrides(t *testing.T) {
	t.Setenv("DEVICE_COMMAND_TTL_SECONDS", "")
	t.Setenv("DEVICE_COMMAND_ACK_TIMEOUT_SECONDS", "not-a-number")
	if TTLSeconds() != defaultTTLSeconds || AckTimeoutSeconds() != defaultAckTimeoutSeconds {
		t.Fatalf("defaults = %d/%d", TTLSeconds(), AckTimeoutSeconds())
	}
	t.Setenv("DEVICE_COMMAND_TTL_SECONDS", "0")
	t.Setenv("DEVICE_COMMAND_ACK_TIMEOUT_SECONDS", "-5")
	if TTLSeconds() != 0 || AckTimeoutSeconds() != defaultAckTimeoutSeconds {
		t.Fatalf("override = %d/%d", TTLSeconds(), AckTimeoutSeconds())
	}
}

func TestReapAllDevicesClearsMirrorAndReportsBothOutcomes(t *testing.T) {
	t.Setenv("DEVICE_COMMAND_TTL_SECONDS", "60")
	t.Setenv("DEVICE_COMMAND_ACK_TIMEOUT_SECONDS", "120")
	store := &fakeStore{
		expired: []db.Gr33ncoreDeviceCommand{{ID: 1, DeviceID: 7, FarmID: 1}, {ID: 2, DeviceID: 7, FarmID: 1}, {ID: 3, DeviceID: 8, FarmID: 2}},
		unknown: []db.Gr33ncoreDeviceCommand{{ID: 4, DeviceID: 9, FarmID: 2}},
	}
	expired, unknown, err := Reap(context.Background(), store, nil)
	if err != nil || expired != 3 || unknown != 1 {
		t.Fatalf("Reap = %d, %d, %v", expired, unknown, err)
	}
	if store.expireArg.DeviceID != nil || store.expireArg.TtlSeconds != 60 {
		t.Fatalf("expire arg = %+v", store.expireArg)
	}
	if len(store.cleared) != 4 || store.logs != 4 {
		t.Fatalf("cleared = %v, logs = %d", store.cleared, store.logs)
	}
}

func TestReapSingleDeviceNeverMarksOtherDevicesUnknown(t *testing.T) {
	t.Setenv("DEVICE_COMMAND_TTL_SECONDS", "60")
	t.Setenv("DEVICE_COMMAND_ACK_TIMEOUT_SECONDS", "120")
	store := &fakeStore{}
	deviceID := int64(7)
	if _, _, err := Reap(context.Background(), store, &deviceID); err != nil {
		t.Fatal(err)
	}
	if store.unknownCalled || *store.expireArg.DeviceID != 7 {
		t.Fatalf("unknownCalled = %v, arg = %+v", store.unknownCalled, store.expireArg)
	}
}

func TestReapDisabledAndFailing(t *testing.T) {
	t.Setenv("DEVICE_COMMAND_TTL_SECONDS", "0")
	t.Setenv("DEVICE_COMMAND_ACK_TIMEOUT_SECONDS", "0")
	store := &fakeStore{}
	if expired, unknown, err := Reap(context.Background(), store, nil); err != nil || expired+unknown != 0 || store.expireArg != nil || store.unknownCalled {
		t.Fatalf("disabled policy still reaped: %d %d %v", expired, unknown, err)
	}
	t.Setenv("DEVICE_COMMAND_TTL_SECONDS", "60")
	store.expireErr = errors.New("database unavailable")
	if _, _, err := Reap(context.Background(), store, nil); err == nil {
		t.Fatal("expected the store failure to be returned")
	}
}
