// SPDX-License-Identifier: Unlicense OR MIT

package notify

import (
	"testing"
)

// TestNoopCancel verifies that the package-internal noop notification
// returns nil from Cancel. Several platform implementations return
// noop{} from CreateNotification because they cannot meaningfully
// dismiss a posted notification, so this contract is load-bearing.
func TestNoopCancel(t *testing.T) {
	var n Notification = noop{}
	if err := n.Cancel(); err != nil {
		t.Errorf("noop.Cancel() = %v, want nil", err)
	}
}

// TestNotifierInterfaceShape locks down the public Notifier interface so
// that future refactors can't silently change the method set: any type
// implementing CreateNotification(string, string) (Notification, error)
// must satisfy Notifier.
func TestNotifierInterfaceShape(t *testing.T) {
	var _ Notifier = stubNotifier{}
}

// stubNotifier is an in-test Notifier implementation. It returns a
// noop notification and never touches the OS.
type stubNotifier struct{}

func (stubNotifier) CreateNotification(_, _ string) (Notification, error) {
	return noop{}, nil
}

func TestStubNotifier_RoundTrip(t *testing.T) {
	var n Notifier = stubNotifier{}
	got, err := n.CreateNotification("hi", "there")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil {
		t.Fatal("expected non-nil Notification")
	}
	if err := got.Cancel(); err != nil {
		t.Errorf("Cancel() = %v, want nil", err)
	}
}

// TestNewNotifier_Smoke verifies that constructing a notifier on the
// host platform succeeds and returns a non-nil value. The returned
// notifier is NOT exercised because that would post a real OS
// notification.
func TestNewNotifier_Smoke(t *testing.T) {
	n, err := NewNotifier()
	if err != nil {
		t.Fatalf("NewNotifier returned error: %v", err)
	}
	if n == nil {
		t.Fatal("NewNotifier returned nil notifier")
	}
}

// TestNotificationCancelInterface confirms that any value satisfying
// Notification has a Cancel() error method that can be called via the
// interface. This guards against accidental method-set drift on the
// noop type, which is used as the default cancellable handle on
// platforms whose backing store cannot revoke notifications.
func TestNotificationCancelInterface(t *testing.T) {
	var n Notification = noop{}
	// Reflect-free: just call it.
	if err := n.Cancel(); err != nil {
		t.Errorf("Cancel() = %v, want nil", err)
	}
}
