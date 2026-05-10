package component_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"

	materials "github.com/nanorele/gio-x/component"
)

// newTestGtx returns a layout.Context suitable for unit tests that need to
// invoke a widget's Layout method without launching a real window.
func newTestGtx(size image.Point) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         &ops,
	}
}

func TestRectLayoutReturnsSize(t *testing.T) {
	r := materials.Rect{
		Color: color.NRGBA{R: 1, G: 2, B: 3, A: 4},
		Size:  image.Pt(40, 30),
		Radii: 5,
	}
	gtx := newTestGtx(image.Pt(100, 100))
	dims := r.Layout(gtx)
	if dims.Size != r.Size {
		t.Fatalf("expected dims.Size to equal Rect.Size %v, got %v", r.Size, dims.Size)
	}
}

func TestRectLayoutZeroSize(t *testing.T) {
	r := materials.Rect{
		Color: color.NRGBA{A: 0xff},
	}
	gtx := newTestGtx(image.Pt(50, 50))
	dims := r.Layout(gtx)
	if dims.Size != (image.Point{}) {
		t.Fatalf("expected dims.Size to be zero, got %v", dims.Size)
	}
}

// Sanity check that the C and D type aliases exposed by the component package
// truly alias layout.Context and layout.Dimensions.
func TestTypeAliases(t *testing.T) {
	var c materials.C
	var d materials.D
	// If the assignments below compile, the aliases are correct.
	var lc layout.Context = c
	var ld layout.Dimensions = d
	_ = lc
	_ = ld
}
