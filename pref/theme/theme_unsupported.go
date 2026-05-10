//go:build !js && !windows && !darwin
// +build !js,!windows,!darwin

package theme

func isDark() (bool, error) {
	return false, ErrNotAvailableAPI
}

func isReducedMotion() (bool, error) {
	return false, ErrNotAvailableAPI
}
