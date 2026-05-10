package theme

import (
	"errors"
	"testing"
)

// TestRegistryPathConstant pins the documented registry path used by
// the Windows isDark() implementation. Microsoft's "Personalize" key
// is where AppsUseLightTheme lives; an accidental rename would silently
// break dark-mode detection.
func TestRegistryPathConstant(t *testing.T) {
	const want = `SOFTWARE\Microsoft\Windows\CurrentVersion\Themes\Personalize`
	if _RegistryPersonalize != want {
		t.Errorf("_RegistryPersonalize = %q; want %q", _RegistryPersonalize, want)
	}
}

// TestGetClientAreaAnimationConstant pins SPI_GETCLIENTAREAANIMATION
// (0x1042) used by the Windows isReducedMotion() implementation.
func TestGetClientAreaAnimationConstant(t *testing.T) {
	if _GetClientAreaAnimation != 0x1042 {
		t.Errorf("_GetClientAreaAnimation = %#x; want 0x1042", _GetClientAreaAnimation)
	}
}

// TestIsDarkNoCrash verifies the Windows isDark() helper does not panic
// and returns either a bool or the documented sentinel error.
func TestIsDarkNoCrash(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("isDark panicked: %v", r)
		}
	}()
	if _, err := isDark(); err != nil && !errors.Is(err, ErrNotAvailableAPI) {
		t.Errorf("isDark() returned unexpected error %v", err)
	}
}

// TestIsReducedMotionNoCrash verifies the Windows isReducedMotion()
// helper does not panic and returns either a bool or the documented
// sentinel error.
func TestIsReducedMotionNoCrash(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("isReducedMotion panicked: %v", r)
		}
	}()
	if _, err := isReducedMotion(); err != nil && !errors.Is(err, ErrNotAvailableAPI) {
		t.Errorf("isReducedMotion() returned unexpected error %v", err)
	}
}
