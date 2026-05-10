// SPDX-License-Identifier: Unlicense OR MIT

//go:build windows
// +build windows

package notify

import (
	"testing"
)

func TestWindowsNotifier_NewNotifierType(t *testing.T) {
	n, err := newNotifier()
	if err != nil {
		t.Fatalf("newNotifier returned error: %v", err)
	}
	if n == nil {
		t.Fatal("newNotifier returned nil")
	}
	wn, ok := n.(*windowsNotifier)
	if !ok {
		t.Fatalf("newNotifier returned %T, want *windowsNotifier", n)
	}
	if wn.icon != "" {
		t.Errorf("freshly-constructed notifier should have empty icon, got %q", wn.icon)
	}
}

func TestWindowsNotifier_ImplementsIconNotifier(t *testing.T) {
	var n Notifier = &windowsNotifier{}
	if _, ok := n.(IconNotifier); !ok {
		t.Fatal("*windowsNotifier should satisfy IconNotifier")
	}
}

func TestWindowsNotifier_DoesNotImplementOngoingNotifier(t *testing.T) {
	// On Windows there is no OngoingNotifier implementation; that is
	// stated explicitly in the package doc comment. Lock it in.
	var n Notifier = &windowsNotifier{}
	if _, ok := n.(OngoingNotifier); ok {
		t.Fatal("*windowsNotifier unexpectedly satisfies OngoingNotifier")
	}
}

func TestWindowsNotifier_UseIconStoresPath(t *testing.T) {
	wn := &windowsNotifier{}
	const path = `C:\path\to\icon.png`
	wn.UseIcon(path)
	if wn.icon != path {
		t.Errorf("UseIcon: icon = %q, want %q", wn.icon, path)
	}
	// Overwriting should replace, not append.
	const path2 = `D:\other.ico`
	wn.UseIcon(path2)
	if wn.icon != path2 {
		t.Errorf("UseIcon overwrite: icon = %q, want %q", wn.icon, path2)
	}
	// Empty path should still be assignable.
	wn.UseIcon("")
	if wn.icon != "" {
		t.Errorf("UseIcon(\"\"): icon = %q, want empty", wn.icon)
	}
}

func TestWindowsNotifier_UseIconViaIconNotifierInterface(t *testing.T) {
	var n Notifier = &windowsNotifier{}
	icn, ok := n.(IconNotifier)
	if !ok {
		t.Fatal("expected IconNotifier")
	}
	icn.UseIcon("foo.ico")
	if got := n.(*windowsNotifier).icon; got != "foo.ico" {
		t.Errorf("icon = %q, want %q", got, "foo.ico")
	}
}
