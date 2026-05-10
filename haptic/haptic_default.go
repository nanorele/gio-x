package haptic

import "github.com/nanorele/gio/app"

// Buzzer provides methods to trigger haptic feedback. All methods are no-ops
// on the platforms supported by this build.
type Buzzer struct {
}

// Buzz attempts to trigger a haptic vibration without blocking. It returns whether
// or not it was successful. If it returns false, it is safe to retry. On unsupported
// platforms, it always returns true.
func (b *Buzzer) Buzz() bool {
	return true
}

// SetView is a no-op on the platforms supported by this build.
func (b *Buzzer) SetView(_ uintptr) {
}

// Shutdown is a no-op on the platforms supported by this build.
func (b *Buzzer) Shutdown() {
}

// Errors returns a channel of errors. Always nil on the platforms supported by this build.
func (b *Buzzer) Errors() <-chan error {
	return nil
}

// NewBuzzer constructs a buzzer.
func NewBuzzer(_ *app.Window) *Buzzer {
	return &Buzzer{}
}
