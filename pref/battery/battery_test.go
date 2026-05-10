package battery

import (
	"errors"
	"testing"
)

// TestErrorsAreDistinct verifies the package-level sentinel errors are
// non-nil and distinct from each other. They are part of the public API.
func TestErrorsAreDistinct(t *testing.T) {
	if ErrNotAvailableAPI == nil {
		t.Error("ErrNotAvailableAPI is nil; expected non-nil sentinel")
	}
	if ErrNoSystemBattery == nil {
		t.Error("ErrNoSystemBattery is nil; expected non-nil sentinel")
	}
	if errors.Is(ErrNotAvailableAPI, ErrNoSystemBattery) {
		t.Error("ErrNotAvailableAPI and ErrNoSystemBattery should be distinct")
	}
}

// TestErrorMessages verifies that the sentinel errors carry stable,
// non-empty messages so callers logging them get useful output.
func TestErrorMessages(t *testing.T) {
	if msg := ErrNotAvailableAPI.Error(); msg == "" {
		t.Error("ErrNotAvailableAPI.Error() is empty")
	}
	if msg := ErrNoSystemBattery.Error(); msg == "" {
		t.Error("ErrNoSystemBattery.Error() is empty")
	}
}

// validBatteryErr reports whether err is one of the documented sentinel
// errors that any battery API may return.
func validBatteryErr(err error) bool {
	return errors.Is(err, ErrNotAvailableAPI) || errors.Is(err, ErrNoSystemBattery)
}

// TestLevelContract verifies the public Level() function adheres to its
// contract: on success it returns a uint8 in [0,100]; on failure it
// returns one of the documented sentinel errors. We do not assert a
// specific value because that depends on the host machine.
func TestLevelContract(t *testing.T) {
	level, err := Level()
	if err != nil {
		if !validBatteryErr(err) {
			t.Errorf("Level() returned unexpected error %v; want sentinel from package", err)
		}
		return
	}
	if level > 100 {
		t.Errorf("Level() = %d; want value in [0,100]", level)
	}
}

// TestIsSavingContract verifies IsSaving() either returns a bool with a
// nil error, or a documented sentinel error.
func TestIsSavingContract(t *testing.T) {
	_, err := IsSaving()
	if err != nil && !validBatteryErr(err) {
		t.Errorf("IsSaving() returned unexpected error %v; want sentinel from package", err)
	}
}

// TestIsChargingContract verifies IsCharging() either returns a bool
// with a nil error, or a documented sentinel error.
func TestIsChargingContract(t *testing.T) {
	_, err := IsCharging()
	if err != nil && !validBatteryErr(err) {
		t.Errorf("IsCharging() returned unexpected error %v; want sentinel from package", err)
	}
}

// TestPublicWrappersDelegate verifies the public package functions
// produce the same result as the underlying platform functions. This
// guards against accidental wiring regressions in battery.go.
func TestPublicWrappersDelegate(t *testing.T) {
	{
		want, wantErr := batteryLevel()
		got, gotErr := Level()
		if got != want || gotErr != wantErr {
			t.Errorf("Level() = (%d,%v); batteryLevel() = (%d,%v); should match",
				got, gotErr, want, wantErr)
		}
	}
	{
		want, wantErr := isSavingBattery()
		got, gotErr := IsSaving()
		if got != want || gotErr != wantErr {
			t.Errorf("IsSaving() = (%v,%v); isSavingBattery() = (%v,%v); should match",
				got, gotErr, want, wantErr)
		}
	}
	{
		want, wantErr := isCharging()
		got, gotErr := IsCharging()
		if got != want || gotErr != wantErr {
			t.Errorf("IsCharging() = (%v,%v); isCharging() = (%v,%v); should match",
				got, gotErr, want, wantErr)
		}
	}
}
