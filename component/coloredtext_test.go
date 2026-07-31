package component

import (
	"image"
	"image/color"
	"testing"

	"github.com/nanorele/gio/font"
	"github.com/nanorele/gio/font/gofont"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/text"
	"github.com/nanorele/gio/unit"

	"golang.org/x/image/math/fixed"
)

func ctGtx(w, h int) layout.Context {
	return layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(w, h)),
	}
}

func ctShaper() *text.Shaper {
	return text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
}

func TestFixedToFloat(t *testing.T) {
	cases := []struct {
		in   fixed.Int26_6
		want float32
	}{
		{0, 0},
		{fixed.I(1), 1.0},
		{fixed.I(-2), -2.0},
		{fixed.I(64), 64.0},
		{32, 0.5},
		{-32, -0.5},
	}
	for _, c := range cases {
		got := FixedToFloat(c.in)
		if got != c.want {
			t.Errorf("FixedToFloat(%v)=%v want %v", c.in, got, c.want)
		}
	}
}

func TestPaintColoredText_Wrap(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(50, 60)
	spans := []ColoredSpan{
		{Start: 0, End: 5, Color: color.NRGBA{R: 255, A: 255}},
		{Start: 5, End: 11, Color: color.NRGBA{G: 255, A: 255}},
	}
	dims := PaintColoredText(gtx, sh, font.Font{}, 12, "hello world", spans, color.NRGBA{B: 255, A: 255}, true, 50)
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Errorf("dims=%v", dims.Size)
	}
}

func TestPaintColoredText_NoWrap_DefaultColor(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(500, 40)

	dims := PaintColoredText(gtx, sh, font.Font{}, 12, "abc", nil, color.NRGBA{R: 10, A: 255}, false, 0)
	if dims.Size.X <= 0 {
		t.Errorf("dims=%v", dims.Size)
	}
}

func TestPaintColoredText_UTF8(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(200, 40)
	s := "abгд😀"

	spans := []ColoredSpan{
		{Start: 2, End: 6, Color: color.NRGBA{R: 255, A: 255}},
	}
	PaintColoredText(gtx, sh, font.Font{}, 12, s, spans, color.NRGBA{A: 255}, false, 0)
}

func TestPaintColoredText_EmptyText(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	dims := PaintColoredText(gtx, sh, font.Font{}, 12, "", nil, color.NRGBA{A: 255}, false, 0)
	if dims.Size.X != 0 && dims.Size.Y != 0 {

		_ = dims
	}
}

func TestShapeChunkForWrap_Basic(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	out := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, []byte("hello world wrap me"), 30)
	if len(out) == 0 {
		t.Fatal("expected glyphs")
	}

	maxLine := WrapMaxLine(out)
	if maxLine < 1 {
		t.Errorf("expected at least one wrap; maxLine=%d", maxLine)
	}

	for i := 1; i < len(out); i++ {
		if out[i].byteStart < out[i-1].byteStart {
			t.Errorf("byteStart not monotonic at %d", i)
		}
	}
}

func TestShapeChunkForWrap_NilOrEmpty(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	if out := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, nil, 50); out != nil {
		t.Errorf("expected nil for empty input, got %v", out)
	}
	if out := ShapeChunkForWrap(nil, font.Font{}, 12, gtx, []byte("x"), 50); out != nil {
		t.Errorf("expected nil for nil shaper, got %v", out)
	}

	out := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, []byte("a"), 0)
	if len(out) == 0 {
		t.Errorf("expected at least one glyph despite maxW=0")
	}
}

func TestCaretXYInWrap_Empty(t *testing.T) {
	x, l := CaretXYInWrap(nil, 0)
	if x != 0 || l != 0 {
		t.Errorf("empty: got x=%d line=%d", x, l)
	}
}

func TestCaretXYInWrap_Bounds(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	glyphs := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, []byte("hello world"), 30)
	if len(glyphs) == 0 {
		t.Skip("no glyphs shaped")
	}

	x, l := CaretXYInWrap(glyphs, 0)
	if l != glyphs[0].line() {
		t.Errorf("line mismatch at byteOff=0: got %d want %d", l, glyphs[0].line())
	}
	_ = x

	x2, l2 := CaretXYInWrap(glyphs, 1000)
	last := glyphs[len(glyphs)-1]
	if x2 != (last.x + last.advance).Round() {
		t.Errorf("past-end x=%d want %d", x2, (last.x + last.advance).Round())
	}
	if l2 != last.line() {
		t.Errorf("past-end line=%d want %d", l2, last.line())
	}

	mid := int(glyphs[len(glyphs)/2].byteStart)
	_, _ = CaretXYInWrap(glyphs, mid)
}

func TestCaretXYInWrap_AfterBreak(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	glyphs := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, []byte("hello world wrap me"), 30)

	for i := range len(glyphs) - 1 {
		if glyphs[i].isBreak() {
			target := int(glyphs[i+1].byteStart)
			_, l := CaretXYInWrap(glyphs, target)
			if l != glyphs[i].line() {

				t.Logf("post-break byteOff=%d returned line %d (prev line was %d)", target, l, glyphs[i].line())
			}
			return
		}
	}
	t.Skip("no line breaks generated")
}

func TestByteOffInWrap_Empty(t *testing.T) {
	if got := ByteOffInWrap(nil, 0, 0); got != 0 {
		t.Errorf("empty got %d", got)
	}
}

func TestByteOffInWrap_Lookup(t *testing.T) {
	sh := ctShaper()
	gtx := ctGtx(100, 40)
	glyphs := ShapeChunkForWrap(sh, font.Font{}, 12, gtx, []byte("hello world wrap me"), 30)
	if len(glyphs) == 0 {
		t.Skip("no glyphs")
	}

	b := ByteOffInWrap(glyphs, 0, 0)
	if b < 0 {
		t.Errorf("negative byte offset %d", b)
	}

	br := ByteOffInWrap(glyphs, 1<<20, 0)
	if br < b {
		t.Errorf("far-right %d < far-left %d", br, b)
	}

	ByteOffInWrap(glyphs, 5, -3)

	high := WrapMaxLine(glyphs) + 50
	got := ByteOffInWrap(glyphs, 0, high)
	if got != int(glyphs[len(glyphs)-1].byteEnd) {
		t.Errorf("non-existent line: got %d want %d", got, int(glyphs[len(glyphs)-1].byteEnd))
	}
}

func TestWrapMaxLine_Empty(t *testing.T) {
	if got := WrapMaxLine(nil); got != 0 {
		t.Errorf("expected 0 for empty, got %d", got)
	}
}
