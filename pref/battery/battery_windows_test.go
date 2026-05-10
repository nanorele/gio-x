package battery

import (
	"testing"
	"unsafe"
)

// TestSystemPowerStatusLayout verifies the size of _SystemPowerStatus
// matches the Win32 SYSTEM_POWER_STATUS struct (1+1+1+1+4+4 = 12 bytes).
// Mismatched layout would cause GetSystemPowerStatus to corrupt memory
// or return garbage, so this guards future field changes.
func TestSystemPowerStatusLayout(t *testing.T) {
	const want = 12
	got := unsafe.Sizeof(_SystemPowerStatus{})
	if got != want {
		t.Errorf("sizeof(_SystemPowerStatus) = %d; want %d", got, want)
	}
}

// TestPowerStatusCallable verifies that calling the underlying Win32
// helper does not panic and returns either a populated struct (no error)
// or an error from the system call. The exact contents are
// machine-dependent and intentionally not asserted.
func TestPowerStatusCallable(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("powerStatus panicked: %v", r)
		}
	}()
	_, _ = powerStatus()
}

// TestBatteryFlagConstants pins the documented Win32 flag values used
// by battery_windows.go. Changing these would silently change behavior.
func TestBatteryFlagConstants(t *testing.T) {
	if _BatteryFlagCharging != 8 {
		t.Errorf("_BatteryFlagCharging = %d; want 8", _BatteryFlagCharging)
	}
	if _BatteryFlagNoSystemBattery != 128 {
		t.Errorf("_BatteryFlagNoSystemBattery = %d; want 128", _BatteryFlagNoSystemBattery)
	}
	if _BatteryFlagUnknownStatus != 255 {
		t.Errorf("_BatteryFlagUnknownStatus = %d; want 255", _BatteryFlagUnknownStatus)
	}
	if _BatteryLifePercentUnknown != 255 {
		t.Errorf("_BatteryLifePercentUnknown = %d; want 255", _BatteryLifePercentUnknown)
	}
}

// TestBatteryLevelRange verifies batteryLevel either returns an error
// or a value in [0,100]. On the unknown/no-battery path the function
// is documented to return 100 with a sentinel error, so 100 with err
// is also valid.
func TestBatteryLevelRange(t *testing.T) {
	level, err := batteryLevel()
	if err == nil && level > 100 {
		t.Errorf("batteryLevel() = (%d, nil); want level in [0,100]", level)
	}
	if err != nil && !validBatteryErr(err) {
		t.Errorf("batteryLevel() returned unexpected error: %v", err)
	}
}
