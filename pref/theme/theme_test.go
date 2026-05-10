package theme

import (
	"errors"
	"testing"
)

// TestErrorSentinel verifies the package-level error is non-nil and
// has a stable, non-empty message.
func TestErrorSentinel(t *testing.T) {
	if ErrNotAvailableAPI == nil {
		t.Fatal("ErrNotAvailableAPI is nil; expected non-nil sentinel")
	}
	if ErrNotAvailableAPI.Error() == "" {
		t.Error("ErrNotAvailableAPI.Error() is empty")
	}
}

// TestIsDarkModeContract verifies IsDarkMode returns either a bool with
// a nil error, or false with the documented sentinel error. We do not
// assert the actual mode because it depends on the host machine.
func TestIsDarkModeContract(t *testing.T) {
	val, err := IsDarkMode()
	if err != nil {
		if !errors.Is(err, ErrNotAvailableAPI) {
			t.Errorf("IsDarkMode() returned unexpected error %v; want ErrNotAvailableAPI", err)
		}
		if val != false {
			t.Errorf("IsDarkMode() returned (%v, %v); want false alongside error", val, err)
		}
	}
	// On nil error, val is a valid bool either way; nothing else to check.
}

// TestIsReducedMotionContract verifies IsReducedMotion returns either a
// bool with a nil error, or false with the documented sentinel error.
func TestIsReducedMotionContract(t *testing.T) {
	val, err := IsReducedMotion()
	if err != nil {
		if !errors.Is(err, ErrNotAvailableAPI) {
			t.Errorf("IsReducedMotion() returned unexpected error %v; want ErrNotAvailableAPI", err)
		}
		if val != false {
			t.Errorf("IsReducedMotion() returned (%v, %v); want false alongside error", val, err)
		}
	}
}

// TestPublicWrappersDelegate verifies the public package functions
// produce the same result as the underlying platform helpers. This
// guards against accidental wiring regressions in theme.go.
func TestPublicWrappersDelegate(t *testing.T) {
	{
		want, wantErr := isDark()
		got, gotErr := IsDarkMode()
		if got != want || gotErr != wantErr {
			t.Errorf("IsDarkMode() = (%v,%v); isDark() = (%v,%v); should match",
				got, gotErr, want, wantErr)
		}
	}
	{
		want, wantErr := isReducedMotion()
		got, gotErr := IsReducedMotion()
		if got != want || gotErr != wantErr {
			t.Errorf("IsReducedMotion() = (%v,%v); isReducedMotion() = (%v,%v); should match",
				got, gotErr, want, wantErr)
		}
	}
}

// TestRepeatedCallsConsistent verifies the OS-backed queries are stable
// across back-to-back calls within a single process — they must not
// flap between an error and a value with no system change.
func TestRepeatedCallsConsistent(t *testing.T) {
	v1, e1 := IsDarkMode()
	v2, e2 := IsDarkMode()
	if (e1 == nil) != (e2 == nil) {
		t.Errorf("IsDarkMode() error presence flapped: e1=%v e2=%v", e1, e2)
	}
	if e1 == nil && e2 == nil && v1 != v2 {
		t.Errorf("IsDarkMode() values flapped: v1=%v v2=%v", v1, v2)
	}

	v1, e1 = IsReducedMotion()
	v2, e2 = IsReducedMotion()
	if (e1 == nil) != (e2 == nil) {
		t.Errorf("IsReducedMotion() error presence flapped: e1=%v e2=%v", e1, e2)
	}
	if e1 == nil && e2 == nil && v1 != v2 {
		t.Errorf("IsReducedMotion() values flapped: v1=%v v2=%v", v1, v2)
	}
}
