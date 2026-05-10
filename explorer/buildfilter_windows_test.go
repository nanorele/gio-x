// SPDX-License-Identifier: Unlicense OR MIT

//go:build windows
// +build windows

package explorer

import (
	"strings"
	"testing"
	"unsafe"
)

// readDoubleNullTerminated reads a UTF-16 buffer starting at p until it
// encounters two consecutive NULL code units, then splits the contents
// on single NULLs. This mirrors the "string-pair" format used by
// Windows' commdlg APIs.
//
// The returned segments DO NOT include the trailing empty string that
// the second NULL would imply.
//
// p must point into a Go-allocated buffer that contains a double-NULL
// terminator within maxScan code units; otherwise the read will run
// off the end. buildFilter satisfies this contract for all test inputs
// here.
func readDoubleNullTerminated(p *uint16) []string {
	if p == nil {
		return nil
	}
	const elemSize = unsafe.Sizeof(uint16(0))
	const maxScan = 1024

	var units []uint16
	prevWasNull := false
	for i := uintptr(0); i < maxScan; i++ {
		v := *(*uint16)(unsafe.Add(unsafe.Pointer(p), i*elemSize))
		if v == 0 && prevWasNull {
			break
		}
		units = append(units, v)
		prevWasNull = (v == 0)
	}
	// Strip a trailing single NULL (the terminator preceding the second
	// NULL on which we broke).
	if len(units) > 0 && units[len(units)-1] == 0 {
		units = units[:len(units)-1]
	}

	var segments []string
	var cur []uint16
	for _, u := range units {
		if u == 0 {
			segments = append(segments, utf16ToString(cur))
			cur = cur[:0]
			continue
		}
		cur = append(cur, u)
	}
	if len(cur) > 0 {
		segments = append(segments, utf16ToString(cur))
	}
	return segments
}

func utf16ToString(s []uint16) string {
	// Manual decode is sufficient for ASCII test data.
	b := make([]rune, 0, len(s))
	for _, u := range s {
		b = append(b, rune(u))
	}
	return string(b)
}

func TestBuildFilter_NilForEmpty(t *testing.T) {
	if got := buildFilter(nil); got != nil {
		t.Fatalf("buildFilter(nil) = %v, want nil", got)
	}
	if got := buildFilter([]string{}); got != nil {
		t.Fatalf("buildFilter([]) = %v, want nil", got)
	}
}

func TestBuildFilter_PrependsWildcardAndUppercases(t *testing.T) {
	exts := []string{".jpg", ".png"}
	p := buildFilter(exts)
	if p == nil {
		t.Fatal("buildFilter returned nil for non-empty input")
	}

	// Side effect: each input element should have been mutated to have
	// the leading '*' wildcard.
	for _, e := range exts {
		if !strings.HasPrefix(e, "*") {
			t.Errorf("expected element to be prefixed with '*', got %q", e)
		}
	}

	segments := readDoubleNullTerminated(p)
	// The Windows commdlg "string-pair" format expects [title, filter].
	if len(segments) != 2 {
		t.Fatalf("expected 2 segments in filter buffer, got %d: %#v", len(segments), segments)
	}
	wantFilter := "*.JPG;*.PNG"
	if segments[0] != wantFilter {
		t.Errorf("title segment = %q, want %q", segments[0], wantFilter)
	}
	if segments[1] != wantFilter {
		t.Errorf("filter segment = %q, want %q", segments[1], wantFilter)
	}
}

func TestBuildFilter_PreservesExistingWildcard(t *testing.T) {
	exts := []string{"*.txt"}
	p := buildFilter(exts)
	if p == nil {
		t.Fatal("buildFilter returned nil")
	}
	if exts[0] != "*.txt" {
		t.Errorf("buildFilter must not double-prefix '*'; got %q", exts[0])
	}
	segments := readDoubleNullTerminated(p)
	if len(segments) != 2 {
		t.Fatalf("expected 2 segments, got %d", len(segments))
	}
	if segments[0] != "*.TXT" || segments[1] != "*.TXT" {
		t.Errorf("got segments %#v, want both = %q", segments, "*.TXT")
	}
}

func TestBuildFilter_SingleExtension(t *testing.T) {
	p := buildFilter([]string{".pdf"})
	if p == nil {
		t.Fatal("buildFilter returned nil")
	}
	segments := readDoubleNullTerminated(p)
	if len(segments) != 2 {
		t.Fatalf("expected 2 segments, got %d: %#v", len(segments), segments)
	}
	if segments[0] != "*.PDF" || segments[1] != "*.PDF" {
		t.Errorf("got %#v, want both = '*.PDF'", segments)
	}
}

func TestOpenFileStructLengthIsNonZero(t *testing.T) {
	// Sanity: the precomputed struct length used by every commdlg call
	// must be non-zero, otherwise GetOpenFileNameW will fail with
	// CDERR_STRUCTSIZE.
	if _OpenFileStructLength == 0 {
		t.Fatal("_OpenFileStructLength is 0")
	}
}
