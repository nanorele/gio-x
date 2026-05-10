package locale

import (
	"testing"

	"golang.org/x/text/language"
)

// TestLocaleNameMaxSize pins the documented Win32
// LOCALE_NAME_MAX_LENGTH value used to size the buffer passed to
// GetUserDefaultLocaleName / GetSystemDefaultLocaleName.
func TestLocaleNameMaxSize(t *testing.T) {
	if _LocaleNameMaxSize != 85 {
		t.Errorf("_LocaleNameMaxSize = %d; want 85 (LOCALE_NAME_MAX_LENGTH)", _LocaleNameMaxSize)
	}
}

// TestGetLanguageReturnsParseableOrEmpty verifies the Windows
// implementation returns either an empty string (no locale) or a
// BCP-47-style tag that x/text/language accepts. We don't pin a
// specific value because the host's locale varies.
func TestGetLanguageReturnsParseableOrEmpty(t *testing.T) {
	got := getLanguage()
	if got == "" {
		// Acceptable: caller will surface ErrNotAvailableAPI.
		return
	}
	if _, err := language.Parse(got); err != nil {
		t.Errorf("getLanguage() returned %q which language.Parse rejected: %v", got, err)
	}
}
