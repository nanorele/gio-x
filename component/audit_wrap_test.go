package component

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/nanorele/gio/font/gofont"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/text"
	"github.com/nanorele/gio/unit"
	"golang.org/x/image/math/fixed"
)

// The three functions below are the pre-binary-search implementations,
// transcribed from git HEAD of coloredtext.go and adapted to the packed
// field accessors. They are the reference the current code must match.

func refCaretXYInWrap(glyphs []WrapGlyph, byteOff int) (xPx, subLine int) {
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

func refByteOffInWrap(glyphs []WrapGlyph, posX, targetLine int) int {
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

func refWrapLineStarts(glyphs []WrapGlyph) []int {
	if len(glyphs) == 0 {
		return []int{0}
	}
	out := make([]int, 0, 16)
	out = append(out, 0)
	lastLine := 0
	for _, g := range glyphs {
		if g.line() != lastLine {
			out = append(out, int(g.byteStart))
			lastLine = g.line()
		}
	}
	return out
}

func auditGtx(ops *op.Ops, dir system.TextDirection) layout.Context {
	gtx := layout.Context{
		Ops:    ops,
		Locale: system.Locale{Language: "en", Direction: dir},
		Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	gtx.Constraints = layout.Exact(image.Pt(4000, 4000))
	return gtx
}

func auditCorpus() []struct {
	name string
	txt  string
} {
	return []struct {
		name string
		txt  string
	}{
		{"empty", ""},
		{"one-rune", "x"},
		{"one-space", " "},
		{"ascii-words", strings.Repeat("the quick brown fox ", 60)},
		{"no-spaces", strings.Repeat("abcdefghij0123456789", 60)},
		{"hard-newlines", strings.Repeat("line one\nline two\n\n", 60)},
		{"tabs", strings.Repeat("\tcol\tcol\t\n", 60)},
		{"trailing-spaces", strings.Repeat("word     \n", 60)},
		{"cyrillic", strings.Repeat("привет мир ", 60)},
		{"cjk", strings.Repeat("你好世界日本語", 60)},
		{"combining", strings.Repeat("éàü ǹ̈ ", 60)},
		{"emoji", strings.Repeat("ab 🙂 cd 👩‍👩‍👧 ef ", 30)},
		{"rtl", strings.Repeat("مرحبا بالعالم ", 40)},
		{"bidi-mixed", strings.Repeat("hello مرحبا world שלום ", 30)},
		{"json-ish", strings.Repeat(`{"key":"value","n":12345,"arr":[1,2,3]},`, 30)},
		{"long-word", strings.Repeat("W", 900)},
		{"narrow-glyphs", strings.Repeat("il", 450)},
	}
}

// TestAuditWrapHitTestEquivalence compares the binary-search hit-test against
// verbatim copies of the linear originals, over every byte offset and a dense
// grid of (x, line) probes, for an adversarial corpus at many wrap widths and
// both locale directions.
func TestAuditWrapHitTestEquivalence(t *testing.T) {
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	fnt := gofont.Collection()[0].Font
	ops := new(op.Ops)

	widths := []int{1, 3, 17, 60, 200, 601, 2000}
	dirs := []system.TextDirection{system.LTR, system.RTL}

	combos, offProbes, xyProbes := 0, 0, 0
	for _, c := range auditCorpus() {
		for _, w := range widths {
			for _, dir := range dirs {
				gtx := auditGtx(ops, dir)
				chunk := []byte(c.txt)
				glyphs := ShapeChunkForWrap(shaper, fnt, unit.Sp(13), gtx, chunk, w)
				combos++

				// byteStart must be non-decreasing — the precondition the
				// binary search in CaretXYInWrap relies on.
				for i := 1; i < len(glyphs); i++ {
					if glyphs[i].byteStart < glyphs[i-1].byteStart {
						t.Fatalf("%s w=%d dir=%v: byteStart decreases at %d (%d after %d)",
							c.name, w, dir, i, glyphs[i].byteStart, glyphs[i-1].byteStart)
					}
					if glyphs[i].line() < glyphs[i-1].line() {
						t.Fatalf("%s w=%d dir=%v: line decreases at %d", c.name, w, dir, i)
					}
				}

				for off := -3; off <= len(chunk)+3; off++ {
					gx, gl := CaretXYInWrap(glyphs, off)
					wx, wl := refCaretXYInWrap(glyphs, off)
					offProbes++
					if gx != wx || gl != wl {
						t.Fatalf("%s w=%d dir=%v off=%d: CaretXYInWrap = (%d,%d), want (%d,%d)",
							c.name, w, dir, off, gx, gl, wx, wl)
					}
				}

				maxLine := WrapMaxLine(glyphs)
				for line := -2; line <= maxLine+2; line++ {
					for x := -20; x <= w+40; x += 7 {
						got := ByteOffInWrap(glyphs, x, line)
						want := refByteOffInWrap(glyphs, x, line)
						xyProbes++
						if got != want {
							t.Fatalf("%s w=%d dir=%v line=%d x=%d: ByteOffInWrap = %d, want %d",
								c.name, w, dir, line, x, got, want)
						}
					}
				}

				gotStarts := WrapLineStarts(glyphs)
				wantStarts := refWrapLineStarts(glyphs)
				if len(gotStarts) != len(wantStarts) {
					t.Fatalf("%s w=%d dir=%v: %d line starts, want %d",
						c.name, w, dir, len(gotStarts), len(wantStarts))
				}
				for i := range gotStarts {
					if gotStarts[i] != wantStarts[i] {
						t.Fatalf("%s w=%d dir=%v: line start %d = %d, want %d",
							c.name, w, dir, i, gotStarts[i], wantStarts[i])
					}
				}
				if cap(gotStarts) < len(gotStarts) {
					t.Fatalf("%s: WrapLineStarts under-reserved", c.name)
				}
			}
		}
	}
	fmt.Printf("wrap hit-test: %d chunks, %d caret probes, %d byte-off probes — all identical to linear reference\n",
		combos, offProbes, xyProbes)
}

// TestAuditShapeChunkIntoReuse checks the buffered variant returns byte-identical
// results to the allocating one when the buffer is recycled across chunks of
// wildly different sizes, including shrinking reuse (stale tail visible in cap).
func TestAuditShapeChunkIntoReuse(t *testing.T) {
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	fnt := gofont.Collection()[0].Font
	ops := new(op.Ops)
	gtx := auditGtx(ops, system.LTR)

	corpus := auditCorpus()
	var buf []WrapGlyph
	for round := 0; round < 4; round++ {
		// Walk large-to-small and back so the buffer is oversized half the time.
		order := make([]int, 0, 2*len(corpus))
		for i := len(corpus) - 1; i >= 0; i-- {
			order = append(order, i)
		}
		for i := range corpus {
			order = append(order, i)
		}
		for _, idx := range order {
			c := corpus[idx]
			chunk := []byte(c.txt)
			for _, w := range []int{13, 137, 601} {
				buf = ShapeChunkForWrapInto(buf, shaper, fnt, unit.Sp(13), gtx, chunk, w)
				want := ShapeChunkForWrap(shaper, fnt, unit.Sp(13), gtx, chunk, w)
				if len(buf) != len(want) {
					t.Fatalf("round %d %s w=%d: %d glyphs, want %d", round, c.name, w, len(buf), len(want))
				}
				for i := range buf {
					if buf[i] != want[i] {
						t.Fatalf("round %d %s w=%d: glyph %d = %+v, want %+v",
							round, c.name, w, i, buf[i], want[i])
					}
				}
			}
		}
	}
	fmt.Printf("ShapeChunkForWrapInto: %d recycled chunks match the allocating path\n", 4*2*len(corpus)*3)
}

// TestAuditWrapGlyphOffsetsRelative pins the contract the int32 narrowing
// depends on: offsets are chunk-relative and never exceed the chunk length.
func TestAuditWrapGlyphOffsetsRelative(t *testing.T) {
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	fnt := gofont.Collection()[0].Font
	ops := new(op.Ops)
	gtx := auditGtx(ops, system.LTR)

	for _, c := range auditCorpus() {
		chunk := []byte(c.txt)
		glyphs := ShapeChunkForWrap(shaper, fnt, unit.Sp(13), gtx, chunk, 200)
		for i, g := range glyphs {
			if g.byteStart < 0 || int(g.byteEnd) > len(chunk) || g.byteEnd < g.byteStart {
				t.Fatalf("%s: glyph %d has out-of-chunk offsets [%d,%d) for chunk of %d",
					c.name, i, g.byteStart, g.byteEnd, len(chunk))
			}
			if g.line() < 0 {
				t.Fatalf("%s: glyph %d has negative line %d", c.name, i, g.line())
			}
		}
	}
}

// TestAuditPaintBufPoisoned renders the same text after deliberately filling
// the shared buffer with garbage of varying length. If PaintColoredText ever
// read past its own writes, the result would depend on that garbage.
func TestAuditPaintBufPoisoned(t *testing.T) {
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	fnt := gofont.Collection()[0].Font

	target := strings.Repeat("colored spans and runs 0123456789 ", 12)
	spans := []ColoredSpan{
		{Start: 0, End: 40, Color: color.NRGBA{R: 0xff, A: 0xff}},
		{Start: 40, End: 90, Color: color.NRGBA{G: 0xff, A: 0xff}},
		{Start: 90, End: len(target), Color: color.NRGBA{B: 0xff, A: 0xff}},
	}
	filler := strings.Repeat("unrelated much longer paint that grows the shared buffer ", 40)

	render := func(txt string, sp []ColoredSpan, wrap bool) layout.Dimensions {
		ops := new(op.Ops)
		gtx := auditGtx(ops, system.LTR)
		gtx.Constraints.Max.X = 600
		return PaintColoredText(gtx, shaper, fnt, unit.Sp(13), txt, sp, color.NRGBA{A: 0xff}, wrap, 600)
	}

	// Fill every buffer the pool hands back with values no real glyph has.
	poison := func() {
		buf := paintBufPool.Get().(*paintBuf)
		g := buf.glyphs[:cap(buf.glyphs)]
		for i := range g {
			g[i] = text.Glyph{X: fixed.I(-99999), Y: -31337, Advance: fixed.I(4242)}
		}
		c := buf.colors[:cap(buf.colors)]
		for i := range c {
			c[i] = color.NRGBA{R: 0x0d, G: 0x0e, B: 0x0a, A: 0x0d}
		}
		paintBufPool.Put(buf)
	}

	for _, wrap := range []bool{true, false} {
		want := render(target, spans, wrap)
		for round := 0; round < 8; round++ {
			render(filler, nil, wrap)
			render("tiny", nil, wrap)
			poison()
			got := render(target, spans, wrap)
			if got != want {
				t.Fatalf("wrap=%v round %d: dims %+v, want %+v", wrap, round, got, want)
			}
		}
	}
	fmt.Printf("PaintColoredText: 16 poisoned-buffer rounds unchanged\n")
}
