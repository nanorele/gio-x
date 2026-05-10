package component_test

import (
	"image"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"

	materials "github.com/nanorele/gio-x/component"
)

func newTestGtxShadow(size image.Point) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Constraints{Min: size, Max: size},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      input.Source{},
		Now:         time.Now(),
		Ops:         &ops,
	}
}

func TestShadowConstructorSetsDefaults(t *testing.T) {
	s := materials.Shadow(unit.Dp(4), unit.Dp(8))
	if s.CornerRadius != unit.Dp(4) {
		t.Errorf("expected CornerRadius 4dp, got %v", s.CornerRadius)
	}
	if s.Elevation != unit.Dp(8) {
		t.Errorf("expected Elevation 8dp, got %v", s.Elevation)
	}
	// Ambient < Penumbra < Umbra alpha for a sensible default shadow.
	if !(s.AmbientColor.A < s.PenumbraColor.A && s.PenumbraColor.A < s.UmbraColor.A) {
		t.Errorf("expected Ambient(%d) < Penumbra(%d) < Umbra(%d)",
			s.AmbientColor.A, s.PenumbraColor.A, s.UmbraColor.A)
	}
	// Defaults should be black-with-low-alpha (R=G=B=0).
	if s.AmbientColor.R != 0 || s.AmbientColor.G != 0 || s.AmbientColor.B != 0 {
		t.Errorf("expected ambient color to be opaque black tint, got %+v", s.AmbientColor)
	}
}

func TestShadowLayoutReturnsConstraintMin(t *testing.T) {
	s := materials.Shadow(unit.Dp(4), unit.Dp(8))
	size := image.Pt(50, 60)
	gtx := newTestGtxShadow(size)
	dims := s.Layout(gtx)
	if dims.Size != size {
		t.Errorf("expected dims.Size=%v, got %v", size, dims.Size)
	}
}

func TestShadowLayoutZeroElevationNoOp(t *testing.T) {
	// Elevation == 0 should still produce a valid layout (a no-op for the
	// gradient drawing path) and should not panic.
	s := materials.Shadow(unit.Dp(4), unit.Dp(0))
	size := image.Pt(30, 30)
	gtx := newTestGtxShadow(size)
	dims := s.Layout(gtx)
	if dims.Size != size {
		t.Errorf("expected dims.Size=%v, got %v", size, dims.Size)
	}
}

func TestShadowLayoutNegativeElevationNoOp(t *testing.T) {
	s := materials.Shadow(unit.Dp(4), unit.Dp(-1))
	size := image.Pt(30, 30)
	gtx := newTestGtxShadow(size)
	dims := s.Layout(gtx)
	if dims.Size != size {
		t.Errorf("expected dims.Size=%v, got %v", size, dims.Size)
	}
}

func TestShadowLayoutZeroSize(t *testing.T) {
	s := materials.Shadow(unit.Dp(2), unit.Dp(4))
	gtx := newTestGtxShadow(image.Pt(0, 0))
	dims := s.Layout(gtx)
	if dims.Size.X != 0 || dims.Size.Y != 0 {
		t.Errorf("expected zero dims, got %+v", dims.Size)
	}
}
