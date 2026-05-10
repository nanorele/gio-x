package haptic

import "testing"

// TestNewBuzzer verifies that NewBuzzer returns a non-nil *Buzzer
// and that it tolerates a nil *app.Window argument (the default
// implementation ignores its argument).
func TestNewBuzzer(t *testing.T) {
	b := NewBuzzer(nil)
	if b == nil {
		t.Fatal("NewBuzzer returned nil; expected non-nil *Buzzer")
	}
}

// TestBuzzerBuzzReturnsTrue verifies that Buzz always returns true
// on the default (no-op) build.
func TestBuzzerBuzzReturnsTrue(t *testing.T) {
	b := NewBuzzer(nil)
	if got := b.Buzz(); got != true {
		t.Errorf("Buzz() = %v, want true", got)
	}
}

// TestBuzzerBuzzIdempotent verifies that calling Buzz multiple times
// continues to return true and does not panic.
func TestBuzzerBuzzIdempotent(t *testing.T) {
	b := NewBuzzer(nil)
	for i := range 5 {
		if got := b.Buzz(); got != true {
			t.Errorf("Buzz() call %d returned %v, want true", i, got)
		}
	}
}

// TestBuzzerSetView verifies that SetView is a no-op and does not panic
// for a variety of uintptr values, including zero.
func TestBuzzerSetView(t *testing.T) {
	b := NewBuzzer(nil)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("SetView panicked: %v", r)
		}
	}()
	b.SetView(0)
	b.SetView(uintptr(0xDEADBEEF))
}

// TestBuzzerShutdown verifies that Shutdown is a no-op and does not panic.
// Calling Shutdown more than once must also be safe.
func TestBuzzerShutdown(t *testing.T) {
	b := NewBuzzer(nil)
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Shutdown panicked: %v", r)
		}
	}()
	b.Shutdown()
	b.Shutdown()
}

// TestBuzzerErrorsIsNil verifies that Errors returns a nil channel on
// the default build, per the documented contract.
func TestBuzzerErrorsIsNil(t *testing.T) {
	b := NewBuzzer(nil)
	if ch := b.Errors(); ch != nil {
		t.Errorf("Errors() = %v, want nil", ch)
	}
}

// TestZeroValueBuzzer verifies that a zero-value Buzzer (not constructed
// via NewBuzzer) also satisfies the no-op contract and does not panic.
// This protects callers that may embed Buzzer in their own structs.
func TestZeroValueBuzzer(t *testing.T) {
	var b Buzzer
	if got := b.Buzz(); got != true {
		t.Errorf("zero-value Buzz() = %v, want true", got)
	}
	if ch := b.Errors(); ch != nil {
		t.Errorf("zero-value Errors() = %v, want nil", ch)
	}
	b.SetView(0)
	b.Shutdown()
}
