//go:build !js && !windows && !linux && !darwin
// +build !js,!windows,!linux,!darwin

package locale

func getLanguage() string {
	return ""
}
