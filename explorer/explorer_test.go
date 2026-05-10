// SPDX-License-Identifier: Unlicense OR MIT

package explorer

import (
	"errors"
	"io"
	"testing"
)

func TestErrUserDeclineNotEqualErrNotAvailable(t *testing.T) {
	if errors.Is(ErrUserDecline, ErrNotAvailable) {
		t.Fatal("ErrUserDecline should not match ErrNotAvailable")
	}
	if ErrUserDecline.Error() == "" || ErrNotAvailable.Error() == "" {
		t.Fatal("sentinel errors must have non-empty messages")
	}
}

func TestNilExplorer_ChooseFile_ReturnsErrNotAvailable(t *testing.T) {
	var e *Explorer
	rc, err := e.ChooseFile(".txt")
	if rc != nil {
		t.Errorf("expected nil reader for nil receiver, got %v", rc)
	}
	if !errors.Is(err, ErrNotAvailable) {
		t.Errorf("expected ErrNotAvailable, got %v", err)
	}
}

func TestNilExplorer_ChooseFiles_ReturnsErrNotAvailable(t *testing.T) {
	var e *Explorer
	rcs, err := e.ChooseFiles(".txt")
	if rcs != nil {
		t.Errorf("expected nil slice for nil receiver, got %v", rcs)
	}
	if !errors.Is(err, ErrNotAvailable) {
		t.Errorf("expected ErrNotAvailable, got %v", err)
	}
}

func TestNilExplorer_CreateFile_ReturnsErrNotAvailable(t *testing.T) {
	var e *Explorer
	wc, err := e.CreateFile("foo.txt")
	if wc != nil {
		t.Errorf("expected nil writer for nil receiver, got %v", wc)
	}
	if !errors.Is(err, ErrNotAvailable) {
		t.Errorf("expected ErrNotAvailable, got %v", err)
	}
}

func TestNilExplorer_ListenEvents_NoPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("ListenEvents on nil receiver panicked: %v", r)
		}
	}()
	var e *Explorer
	e.ListenEvents(nil)
}

// TestNewExplorer_AssignsUniqueIDsAndRegistersInActiveMap exercises the
// pure-Go bookkeeping in NewExplorer: ID assignment from the package
// counter and registration in the package-level active map. The Windows
// implementation of newExplorer ignores its window argument, so passing
// nil is safe and does not open any UI.
func TestNewExplorer_AssignsUniqueIDsAndRegistersInActiveMap(t *testing.T) {
	e1 := NewExplorer(nil)
	if e1 == nil {
		t.Fatal("NewExplorer returned nil")
	}
	e2 := NewExplorer(nil)
	if e2 == nil {
		t.Fatal("NewExplorer returned nil")
	}
	if e1.id == e2.id {
		t.Errorf("NewExplorer assigned duplicate ids %d == %d", e1.id, e2.id)
	}
	if e2.id != e1.id+1 {
		t.Errorf("NewExplorer ids not strictly increasing: e1.id=%d e2.id=%d", e1.id, e2.id)
	}

	for _, e := range []*Explorer{e1, e2} {
		got, ok := active.Load(e.id)
		if !ok {
			t.Errorf("active map missing entry for id %d", e.id)
			continue
		}
		if got != any(e.explorer) {
			t.Errorf("active[%d] = %v, want %v", e.id, got, e.explorer)
		}
	}
}

// TestDeprecated_ReadFile_NilDefaultExplorer verifies that the deprecated
// package-level ReadFile helper safely returns ErrNotAvailable when no
// DefaultExplorer has been configured, instead of panicking on nil deref.
func TestDeprecated_ReadFile_NilDefaultExplorer(t *testing.T) {
	prev := DefaultExplorer
	DefaultExplorer = nil
	t.Cleanup(func() { DefaultExplorer = prev })

	rc, err := ReadFile(".txt")
	if rc != nil {
		t.Errorf("expected nil reader, got %v", rc)
	}
	if !errors.Is(err, ErrNotAvailable) {
		t.Errorf("expected ErrNotAvailable, got %v", err)
	}
}

func TestDeprecated_WriteFile_NilDefaultExplorer(t *testing.T) {
	prev := DefaultExplorer
	DefaultExplorer = nil
	t.Cleanup(func() { DefaultExplorer = prev })

	wc, err := WriteFile("foo.txt")
	if wc != nil {
		t.Errorf("expected nil writer, got %v", wc)
	}
	if !errors.Is(err, ErrNotAvailable) {
		t.Errorf("expected ErrNotAvailable, got %v", err)
	}
}

// Compile-time assertion: result struct can be constructed with the
// expected field types. This is mostly to lock the internal contract
// in place; runtime check is trivial.
func TestResultStructShape(t *testing.T) {
	r := result{file: "anything", error: io.EOF}
	if r.file == nil {
		t.Error("file field should accept non-nil interface")
	}
	if !errors.Is(r.error, io.EOF) {
		t.Error("error field should round-trip")
	}
}
