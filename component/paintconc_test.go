package component

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/color"
	"strings"
	"sync"
	"testing"

	"github.com/nanorele/gio/font/gofont"
	"github.com/nanorele/gio/gpu/headless"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/text"
	"github.com/nanorele/gio/unit"
)

const concPaintW, concPaintH = 400, 300

// concPaintScene builds one window's worth of coloured text into its own ops
// buffer with its own shaper, so the only state a concurrent run can share is
// the package-level paint buffer.
func concPaintScene(i int) *op.Ops {
	shaper := text.NewShaper(text.NoSystemFonts(), text.WithCollection(gofont.Collection()))
	fnt := gofont.Collection()[0].Font
	txt := strings.Repeat("window "+string(rune('A'+i))+" paints coloured runs 0123456789 ", 6+i)
	spans := []ColoredSpan{
		{Start: 0, End: 30, Color: color.NRGBA{R: uint8(40 * i), G: 0x20, B: 0x30, A: 0xff}},
		{Start: 30, End: 90, Color: color.NRGBA{R: 0x20, G: uint8(30 * i), B: 0x40, A: 0xff}},
		{Start: 90, End: len(txt), Color: color.NRGBA{R: 0x10, G: 0x50, B: uint8(20 * i), A: 0xff}},
	}
	ops := new(op.Ops)
	gtx := layout.Context{
		Ops:         ops,
		Locale:      system.Locale{Language: "en", Direction: system.LTR},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(concPaintW, concPaintH)),
	}
	PaintColoredText(gtx, shaper, fnt, unit.Sp(13), txt, spans,
		color.NRGBA{A: 0xff}, true, concPaintW)
	return ops
}

func concPaintHash(t *testing.T, win *headless.Window, ops *op.Ops) string {
	t.Helper()
	if err := win.Frame(ops); err != nil {
		t.Fatalf("gpu frame: %v", err)
	}
	img := image.NewRGBA(image.Rect(0, 0, concPaintW, concPaintH))
	if err := win.Screenshot(img); err != nil {
		t.Fatalf("screenshot: %v", err)
	}
	sum := sha256.Sum256(img.Pix)
	return hex.EncodeToString(sum[:8])
}

// TestPaintColoredTextConcurrent renders several independent scenes from
// separate goroutines, mirroring a multi-window Gio app where every window
// runs its own frame loop. Each scene has its own shaper and ops buffer, so
// any difference from the sequential rendering can only come from state
// PaintColoredText shares between callers.
func TestPaintColoredTextConcurrent(t *testing.T) {
	const workers = 6
	win, err := headless.NewWindow(concPaintW, concPaintH)
	if err != nil {
		t.Skipf("headless GPU backend unavailable: %v", err)
	}
	defer win.Release()

	want := make([]string, workers)
	for i := range want {
		want[i] = concPaintHash(t, win, concPaintScene(i))
	}

	for round := 0; round < 20; round++ {
		var wg sync.WaitGroup
		out := make([]*op.Ops, workers)
		wg.Add(workers)
		for i := 0; i < workers; i++ {
			go func(i int) {
				defer wg.Done()
				out[i] = concPaintScene(i)
			}(i)
		}
		wg.Wait()
		for i, ops := range out {
			if got := concPaintHash(t, win, ops); got != want[i] {
				t.Fatalf("round %d worker %d: framebuffer %s, want %s — concurrent callers corrupted each other",
					round, i, got, want[i])
			}
		}
	}
}
