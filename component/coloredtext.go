package component

import (
	"image"
	"image/color"
	"sort"
	"sync"
	"unicode/utf8"

	"github.com/nanorele/gio/f32"
	"github.com/nanorele/gio/font"
	"github.com/nanorele/gio/io/semantic"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/op/clip"
	"github.com/nanorele/gio/op/paint"
	"github.com/nanorele/gio/text"
	"github.com/nanorele/gio/unit"

	"golang.org/x/image/math/fixed"
)

type ColoredSpan struct {
	Start, End int
	Color      color.NRGBA
}

// maxShapedRunGlyphs caps the length of a single shaper.Shape run. Shorter
// runs hit the path cache far more often (13x less garbage measured), at the
// price of more GPU draw calls. Tuned against TestFrameTime; do not change
// without re-measuring the GPU side.
const maxShapedRunGlyphs = 16

// paintBuf holds the per-line glyph and colour runs of one PaintColoredText
// call. Buffers are recycled through paintBufPool rather than kept in a
// package variable: a multi-window app runs a frame loop per window, and two
// windows painting coloured text at once would otherwise write into the same
// backing array. shaper.Shape/Bitmaps copy what they need, so a buffer is
// free for reuse as soon as its call returns.
type paintBuf struct {
	glyphs []text.Glyph
	colors []color.NRGBA
}

// paintBufMaxGlyphs bounds what goes back into the pool. A single unwrapped
// line can shape to megabytes of glyphs; recycling that would keep the peak
// alive for the process's lifetime.
const paintBufMaxGlyphs = 8 << 10

var paintBufPool = sync.Pool{New: func() any { return new(paintBuf) }}

func PaintColoredText(
	gtx layout.Context,
	shaper *text.Shaper,
	fnt font.Font,
	size unit.Sp,
	txt string,
	spans []ColoredSpan,
	defaultColor color.NRGBA,
	wrap bool,
	maxW int,
) layout.Dimensions {
	cs := gtx.Constraints
	textSize := fixed.I(gtx.Sp(size))

	params := text.Parameters{
		Font:    fnt,
		PxPerEm: textSize,
		Locale:  gtx.Locale,
	}
	if wrap {
		params.WrapPolicy = text.WrapGraphemes
		params.MaxWidth = maxW
	} else {
		params.MaxLines = 1
		params.MaxWidth = 1 << 24
	}
	shaper.LayoutString(params, txt)

	m := op.Record(gtx.Ops)
	viewport := image.Rectangle{Max: cs.Max}
	semantic.LabelOp(txt).Add(gtx.Ops)

	buf := paintBufPool.Get().(*paintBuf)
	var (
		lineGlyphs = buf.glyphs[:0]
		lineColors = buf.colors[:0]
		first      = true
		baseline   int
		bounds     image.Rectangle
		byteIdx    int
		spanIdx    int
	)

	colorAtByte := func(b int) color.NRGBA {
		for spanIdx < len(spans) && spans[spanIdx].End <= b {
			spanIdx++
		}
		if spanIdx < len(spans) && b >= spans[spanIdx].Start && b < spans[spanIdx].End {
			return spans[spanIdx].Color
		}
		return defaultColor
	}

	origin := layout.FPt(viewport.Min)
	flushLine := func() {
		if len(lineGlyphs) == 0 {
			return
		}
		for i := 0; i < len(lineGlyphs); {
			j := i + 1
			curCol := lineColors[i]
			max := i + maxShapedRunGlyphs
			for j < len(lineGlyphs) && j < max && lineColors[j] == curCol {
				j++
			}
			runOff := f32.Point{
				X: FixedToFloat(lineGlyphs[i].X),
				Y: float32(lineGlyphs[i].Y),
			}.Sub(origin)
			t := op.Affine(f32.AffineId().Offset(runOff)).Push(gtx.Ops)
			outline := clip.Outline{Path: shaper.Shape(lineGlyphs[i:j])}.Op().Push(gtx.Ops)
			paint.ColorOp{Color: curCol}.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			outline.Pop()
			t.Pop()
			i = j
		}
		if call := shaper.Bitmaps(lineGlyphs); call != (op.CallOp{}) {
			bmpOff := f32.Point{
				X: FixedToFloat(lineGlyphs[0].X),
				Y: float32(lineGlyphs[0].Y),
			}.Sub(origin)
			bt := op.Affine(f32.AffineId().Offset(bmpOff)).Push(gtx.Ops)
			call.Add(gtx.Ops)
			bt.Pop()
		}
		lineGlyphs = lineGlyphs[:0]
		lineColors = lineColors[:0]
	}

	for g, ok := shaper.NextGlyph(); ok; g, ok = shaper.NextGlyph() {
		logicalBounds := image.Rectangle{
			Min: image.Pt(g.X.Floor(), int(g.Y)-g.Ascent.Ceil()),
			Max: image.Pt((g.X + g.Advance).Ceil(), int(g.Y)+g.Descent.Ceil()),
		}
		if first {
			first = false
			baseline = int(g.Y)
			bounds = logicalBounds
		} else {
			if logicalBounds.Min.X < bounds.Min.X {
				bounds.Min.X = logicalBounds.Min.X
			}
			if logicalBounds.Min.Y < bounds.Min.Y {
				bounds.Min.Y = logicalBounds.Min.Y
			}
			if logicalBounds.Max.X > bounds.Max.X {
				bounds.Max.X = logicalBounds.Max.X
			}
			if logicalBounds.Max.Y > bounds.Max.Y {
				bounds.Max.Y = logicalBounds.Max.Y
			}
		}

		col := colorAtByte(byteIdx)
		lineGlyphs = append(lineGlyphs, g)
		lineColors = append(lineColors, col)

		for r := uint32(0); r < g.Runes; r++ {
			if byteIdx >= len(txt) {
				break
			}
			_, sz := utf8.DecodeRuneInString(txt[byteIdx:])
			byteIdx += sz
		}

		if g.Flags&text.FlagLineBreak != 0 {
			flushLine()
		}
	}
	flushLine()
	if cap(lineGlyphs) <= paintBufMaxGlyphs {
		buf.glyphs = lineGlyphs[:0]
		buf.colors = lineColors[:0]
		paintBufPool.Put(buf)
	}

	call := m.Stop()
	clipStack := clip.Rect(viewport).Push(gtx.Ops)
	call.Add(gtx.Ops)
	dims := layout.Dimensions{Size: bounds.Size()}
	dims.Size = cs.Constrain(dims.Size)
	dims.Baseline = dims.Size.Y - baseline
	clipStack.Pop()
	return dims
}

func FixedToFloat(i fixed.Int26_6) float32 {
	return float32(i) / 64.0
}

// WrapGlyph is one shaped glyph of a wrapped chunk. Byte offsets are
// relative to the chunk passed to ShapeChunkForWrap, not to the document.
// The struct is kept at 20 bytes on purpose: hit-testing materialises one
// per glyph for chunks up to 128 KB.
type WrapGlyph struct {
	byteStart int32
	byteEnd   int32
	x         fixed.Int26_6
	advance   fixed.Int26_6
	lineBits  uint32
}

const wrapBreakBit = 1 << 31

func (g WrapGlyph) line() int     { return int(g.lineBits &^ wrapBreakBit) }
func (g WrapGlyph) isBreak() bool { return g.lineBits&wrapBreakBit != 0 }

func ShapeChunkForWrap(
	shaper *text.Shaper,
	fnt font.Font,
	size unit.Sp,
	gtx layout.Context,
	chunkText []byte,
	maxW int,
) []WrapGlyph {
	return ShapeChunkForWrapInto(nil, shaper, fnt, size, gtx, chunkText, maxW)
}

// ShapeChunkForWrapInto is ShapeChunkForWrap writing into dst, which is
// grown as needed and returned. Passing a buffer of sufficient capacity
// makes the call allocation-free.
func ShapeChunkForWrapInto(
	dst []WrapGlyph,
	shaper *text.Shaper,
	fnt font.Font,
	size unit.Sp,
	gtx layout.Context,
	chunkText []byte,
	maxW int,
) []WrapGlyph {
	dst = dst[:0]
	if len(chunkText) == 0 || shaper == nil {
		return dst
	}
	if maxW < 1 {
		maxW = 1
	}
	shaper.LayoutString(text.Parameters{
		Font:       fnt,
		PxPerEm:    fixed.I(gtx.Sp(size)),
		Locale:     gtx.Locale,
		WrapPolicy: text.WrapGraphemes,
		MaxWidth:   maxW,
	}, string(chunkText))

	// The rune count bounds the glyph count in all but pathological
	// shaping cases: one make instead of log2(n) doubling copies.
	if n := utf8.RuneCount(chunkText); cap(dst) < n {
		dst = make([]WrapGlyph, 0, n)
	}
	line := uint32(0)
	byteAccum := 0
	for g, ok := shaper.NextGlyph(); ok; g, ok = shaper.NextGlyph() {
		runeBytes := 0
		for r := uint32(0); r < g.Runes && byteAccum+runeBytes < len(chunkText); r++ {
			_, sz := utf8.DecodeRune(chunkText[byteAccum+runeBytes:])
			runeBytes += sz
		}
		bits := line
		if g.Flags&text.FlagLineBreak != 0 {
			bits |= wrapBreakBit
		}
		dst = append(dst, WrapGlyph{
			byteStart: int32(byteAccum),
			byteEnd:   int32(byteAccum + runeBytes),
			x:         g.X,
			advance:   g.Advance,
			lineBits:  bits,
		})
		byteAccum += runeBytes
		if g.Flags&text.FlagLineBreak != 0 {
			line++
		}
	}
	return dst
}

func CaretXYInWrap(glyphs []WrapGlyph, byteOff int) (xPx, subLine int) {
	if len(glyphs) == 0 {
		return 0, 0
	}
	if byteOff <= 0 {
		return glyphs[0].x.Round(), glyphs[0].line()
	}
	// byteStart is non-decreasing in glyph order regardless of text
	// direction, so the first glyph at or past byteOff is found by
	// binary search.
	i := sort.Search(len(glyphs), func(i int) bool {
		return byteOff <= int(glyphs[i].byteStart)
	})
	if i == len(glyphs) {
		last := glyphs[len(glyphs)-1]
		return (last.x + last.advance).Round(), last.line()
	}
	if byteOff == int(glyphs[i].byteStart) && i > 0 && glyphs[i-1].isBreak() {
		prev := glyphs[i-1]
		return (prev.x + prev.advance).Round(), prev.line()
	}
	return glyphs[i].x.Round(), glyphs[i].line()
}

func ByteOffInWrap(glyphs []WrapGlyph, posX, targetLine int) int {
	if len(glyphs) == 0 {
		return 0
	}
	if targetLine < 0 {
		targetLine = 0
	}
	// Lines are numbered monotonically, so the line's glyph range is
	// found by binary search; the scan inside the line stays linear
	// because x is not monotonic for mixed-direction text.
	firstIdx := sort.Search(len(glyphs), func(i int) bool {
		return glyphs[i].line() >= targetLine
	})
	if firstIdx == len(glyphs) || glyphs[firstIdx].line() != targetLine {
		return int(glyphs[len(glyphs)-1].byteEnd)
	}
	lastIdx := firstIdx + sort.Search(len(glyphs)-firstIdx, func(i int) bool {
		return glyphs[firstIdx+i].line() > targetLine
	}) - 1
	posXf := fixed.I(posX)
	for i := firstIdx; i <= lastIdx; i++ {
		g := glyphs[i]
		if posXf < g.x+g.advance/2 {
			return int(g.byteStart)
		}
	}
	return int(glyphs[lastIdx].byteEnd)
}

func WrapMaxLine(glyphs []WrapGlyph) int {
	if len(glyphs) == 0 {
		return 0
	}
	return glyphs[len(glyphs)-1].line()
}

func WrapLineStarts(glyphs []WrapGlyph) []int {
	return WrapLineStartsInto(make([]int, 0, WrapMaxLine(glyphs)+1), glyphs)
}

// WrapLineStartsInto is WrapLineStarts writing into dst, which is grown as
// needed and returned. Passing a buffer of sufficient capacity makes the
// call allocation-free.
func WrapLineStartsInto(dst []int, glyphs []WrapGlyph) []int {
	dst = append(dst[:0], 0)
	lastLine := 0
	for _, g := range glyphs {
		if l := g.line(); l != lastLine {
			dst = append(dst, int(g.byteStart))
			lastLine = l
		}
	}
	return dst
}

// WrapLineStartsFor streams NextGlyph and collects the byte offsets that
// start each wrapped line, without materialising a []WrapGlyph. out is
// reused when its capacity suffices.
func WrapLineStartsFor(
	shaper *text.Shaper,
	fnt font.Font,
	size unit.Sp,
	gtx layout.Context,
	chunkText []byte,
	maxW int,
	out []int,
) []int {
	out = out[:0]
	if len(chunkText) == 0 || shaper == nil {
		return append(out, 0)
	}
	if maxW < 1 {
		maxW = 1
	}
	shaper.LayoutString(text.Parameters{
		Font:       fnt,
		PxPerEm:    fixed.I(gtx.Sp(size)),
		Locale:     gtx.Locale,
		WrapPolicy: text.WrapGraphemes,
		MaxWidth:   maxW,
	}, string(chunkText))

	out = append(out, 0)
	byteAccum := 0
	broke := false
	for g, ok := shaper.NextGlyph(); ok; g, ok = shaper.NextGlyph() {
		if broke {
			out = append(out, byteAccum)
			broke = false
		}
		runeBytes := 0
		for r := uint32(0); r < g.Runes && byteAccum+runeBytes < len(chunkText); r++ {
			_, sz := utf8.DecodeRune(chunkText[byteAccum+runeBytes:])
			runeBytes += sz
		}
		byteAccum += runeBytes
		if g.Flags&text.FlagLineBreak != 0 {
			broke = true
		}
	}
	return out
}
