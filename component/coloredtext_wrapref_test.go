package component

import (
	"testing"

	"github.com/nanorele/gio/font"

	"golang.org/x/image/math/fixed"
)

// caretXYInWrapLinear is the pre-binary-search reference implementation.
func caretXYInWrapLinear(glyphs []WrapGlyph, byteOff int) (xPx, subLine int) {
	if len(glyphs) == 0 {
		return 0, 0
	}
	if byteOff <= 0 {
		return glyphs[0].x.Round(), glyphs[0].line()
	}
	for i, g := range glyphs {
		if byteOff <= int(g.byteStart) {
			if byteOff == int(g.byteStart) && i > 0 && glyphs[i-1].isBreak() {
				prev := glyphs[i-1]
				return (prev.x + prev.advance).Round(), prev.line()
			}
			return g.x.Round(), g.line()
		}
	}
	last := glyphs[len(glyphs)-1]
	return (last.x + last.advance).Round(), last.line()
}

// byteOffInWrapLinear is the pre-binary-search reference implementation.
func byteOffInWrapLinear(glyphs []WrapGlyph, posX, targetLine int) int {
	if len(glyphs) == 0 {
		return 0
	}
	if targetLine < 0 {
		targetLine = 0
	}
	firstIdx, lastIdx := -1, -1
	for i, g := range glyphs {
		if g.line() == targetLine {
			if firstIdx < 0 {
				firstIdx = i
			}
			lastIdx = i
		} else if g.line() > targetLine {
			break
		}
	}
	if firstIdx < 0 {
		return int(glyphs[len(glyphs)-1].byteEnd)
	}
	posXf := fixed.I(posX)
	for i := firstIdx; i <= lastIdx; i++ {
		g := glyphs[i]
		if posXf < g.x+g.advance/2 {
			return int(g.byteStart)
		}
	}
	return int(glyphs[lastIdx].byteEnd)
}

func wrapRefChunks() [][]byte {
	return [][]byte{
		[]byte("hello world wrap me around and around again"),
		[]byte("abгд😀 mixed юникод text with воды and more слов here"),
		[]byte("one\ntwo\nthree\nlines with\nhard breaks and wrapping text inside"),
		[]byte("x"),
		[]byte("   leading spaces and trailing   "),
	}
}

func TestCaretXYInWrap_MatchesLinear(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	for _, chunk := range wrapRefChunks() {
		glyphs := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, chunk, 40)
		for off := -1; off <= len(chunk)+2; off++ {
			wx, wl := caretXYInWrapLinear(glyphs, off)
			gx, gl := CaretXYInWrap(glyphs, off)
			if wx != gx || wl != gl {
				t.Fatalf("chunk %q byteOff=%d: binary (%d,%d) != linear (%d,%d)",
					chunk, off, gx, gl, wx, wl)
			}
		}
	}
}

func TestByteOffInWrap_MatchesLinear(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	for _, chunk := range wrapRefChunks() {
		glyphs := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, chunk, 40)
		maxLine := WrapMaxLine(glyphs)
		for line := -2; line <= maxLine+2; line++ {
			for x := -5; x <= 120; x += 3 {
				want := byteOffInWrapLinear(glyphs, x, line)
				got := ByteOffInWrap(glyphs, x, line)
				if got != want {
					t.Fatalf("chunk %q x=%d line=%d: binary %d != linear %d",
						chunk, x, line, got, want)
				}
			}
		}
	}
}

func TestShapeChunkForWrapInto_ReusesBuffer(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	chunk := []byte("hello world wrap me around")

	first := ShapeChunkForWrapInto(nil, sh, font.Font{}, 12, gtx, chunk, 30)
	if len(first) == 0 {
		t.Fatal("expected glyphs")
	}
	buf := first
	second := ShapeChunkForWrapInto(buf, sh, font.Font{}, 12, gtx, chunk, 30)
	if len(second) != len(first) {
		t.Fatalf("len changed on reuse: %d != %d", len(second), len(first))
	}
	if cap(second) != cap(buf) || &second[:1][0] != &buf[:1][0] {
		t.Error("buffer of sufficient capacity was not reused")
	}

	empty := ShapeChunkForWrapInto(buf, sh, font.Font{}, 12, gtx, nil, 30)
	if len(empty) != 0 {
		t.Errorf("empty input: len=%d", len(empty))
	}
}

func TestShapeChunkForWrap_MatchesInto(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	chunk := []byte("hello world wrap me around and around")
	a := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, chunk, 30)
	b := ShapeChunkForWrapInto(make([]WrapGlyph, 7), sh, font.Font{}, 12, gtx, chunk, 30)
	if len(a) != len(b) {
		t.Fatalf("len %d != %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("glyph %d differs: %+v != %+v", i, a[i], b[i])
		}
	}
}

func TestWrapLineStartsInto_MatchesAndReuses(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	chunk := []byte("hello world wrap me around and around")
	glyphs := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, chunk, 30)

	want := WrapLineStarts(glyphs)
	buf := make([]int, 0, len(want)+4)
	got := WrapLineStartsInto(buf, glyphs)
	if len(got) != len(want) {
		t.Fatalf("len %d != %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("start %d differs: %d != %d", i, got[i], want[i])
		}
	}
	if cap(got) != cap(buf) {
		t.Error("buffer of sufficient capacity was not reused")
	}

	if empty := WrapLineStartsInto(nil, nil); len(empty) != 1 || empty[0] != 0 {
		t.Errorf("empty glyphs: got %v want [0]", empty)
	}
}

func TestWrapLineStartsFor_MatchesMaterialised(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	for _, chunk := range wrapRefChunks() {
		glyphs := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, chunk, 40)
		want := WrapLineStarts(glyphs)
		got := WrapLineStartsFor(sh, font.Font{}, 12, gtx, chunk, 40, nil)
		if len(got) != len(want) {
			t.Fatalf("chunk %q: len %d != %d (%v vs %v)", chunk, len(got), len(want), got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("chunk %q start %d: %d != %d", chunk, i, got[i], want[i])
			}
		}
	}
}
