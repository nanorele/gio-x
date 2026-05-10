// SPDX-License-Identifier: Unlicense OR MIT

//go:build !darwin
// +build !darwin

package explorer

import (
	"errors"
	"io"
	"testing"
)

// On non-darwin builds, File is a zero-sized stub whose I/O operations
// uniformly return ErrNotAvailable, and whose Name/Size return empty
// values. These checks lock that contract in place.
func TestFileStub_ReadReturnsErrNotAvailable(t *testing.T) {
	f := &File{}
	buf := make([]byte, 8)
	n, err := f.Read(buf)
	if n != 0 {
		t.Errorf("Read n = %d, want 0", n)
	}
	if !errors.Is(err, ErrNotAvailable) {
		t.Errorf("Read err = %v, want ErrNotAvailable", err)
	}
}

func TestFileStub_WriteReturnsErrNotAvailable(t *testing.T) {
	f := &File{}
	n, err := f.Write([]byte("hello"))
	if n != 0 {
		t.Errorf("Write n = %d, want 0", n)
	}
	if !errors.Is(err, ErrNotAvailable) {
		t.Errorf("Write err = %v, want ErrNotAvailable", err)
	}
}

func TestFileStub_CloseReturnsErrNotAvailable(t *testing.T) {
	f := &File{}
	if err := f.Close(); !errors.Is(err, ErrNotAvailable) {
		t.Errorf("Close err = %v, want ErrNotAvailable", err)
	}
}

func TestFileStub_NameAndSize(t *testing.T) {
	f := &File{}
	if got := f.Name(); got != "" {
		t.Errorf("Name() = %q, want empty", got)
	}
	if got := f.Size(); got != 0 {
		t.Errorf("Size() = %d, want 0", got)
	}
}

// Interface conformance: even though the stub is non-functional, it must
// satisfy the standard io interfaces it advertises so that callers can
// pass it where an io.ReadWriteCloser is expected.
func TestFileStub_ImplementsIOInterfaces(t *testing.T) {
	var _ io.Reader = (*File)(nil)
	var _ io.Writer = (*File)(nil)
	var _ io.Closer = (*File)(nil)
	var _ io.ReadWriteCloser = (*File)(nil)
}
