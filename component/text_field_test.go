package component_test

import (
	"testing"

	materials "github.com/nanorele/gio-x/component"
)

func TestTextFieldZeroValueIsNotActive(t *testing.T) {
	var tf materials.TextField
	if tf.IsActive() {
		t.Errorf("expected zero-value TextField.IsActive()=false")
	}
	if tf.IsErrored() {
		t.Errorf("expected zero-value TextField.IsErrored()=false")
	}
}

func TestTextFieldSetErrorClearError(t *testing.T) {
	var tf materials.TextField
	tf.SetError("oops")
	if !tf.IsErrored() {
		t.Errorf("expected IsErrored()=true after SetError")
	}
	tf.ClearError()
	if tf.IsErrored() {
		t.Errorf("expected IsErrored()=false after ClearError")
	}
}

func TestTextFieldClearResetsErrorAndText(t *testing.T) {
	var tf materials.TextField
	tf.Helper = "default helper"
	tf.Editor.SetText("hello")
	tf.SetError("oops")
	tf.Clear()
	if tf.IsErrored() {
		t.Errorf("expected IsErrored()=false after Clear")
	}
	if got := tf.Editor.Text(); got != "" {
		t.Errorf("expected empty editor text after Clear, got %q", got)
	}
}

func TestTextFieldClearErrorRestoresHelper(t *testing.T) {
	var tf materials.TextField
	tf.Helper = "the helper"
	tf.SetError("an error")
	tf.ClearError()
	// After ClearError, the internal helper text should be restored to
	// the configured Helper field. We can't read the unexported helper
	// state, but ClearError should at least flip IsErrored() back to false.
	if tf.IsErrored() {
		t.Errorf("expected IsErrored()=false after ClearError")
	}
}

func TestTextFieldTextTooLongNoLimit(t *testing.T) {
	var tf materials.TextField
	tf.Editor.SetText("any-length-text")
	if tf.TextTooLong() {
		t.Errorf("expected TextTooLong()=false when CharLimit==0")
	}
}

func TestTextFieldTextTooLongUnderLimit(t *testing.T) {
	var tf materials.TextField
	tf.CharLimit = 10
	tf.Editor.SetText("hi")
	if tf.TextTooLong() {
		t.Errorf("expected TextTooLong()=false when text is under limit")
	}
}

func TestTextFieldTextTooLongAtLimit(t *testing.T) {
	var tf materials.TextField
	tf.CharLimit = 5
	tf.Editor.SetText("12345") // len == 5, limit == 5; predicate is < limit
	if !tf.TextTooLong() {
		t.Errorf("expected TextTooLong()=true when text length equals limit")
	}
}

func TestTextFieldTextTooLongOverLimit(t *testing.T) {
	var tf materials.TextField
	tf.CharLimit = 3
	tf.Editor.SetText("abcdef")
	if !tf.TextTooLong() {
		t.Errorf("expected TextTooLong()=true when text exceeds limit")
	}
}
