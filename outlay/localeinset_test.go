package outlay

import (
	"image"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"
)

func newInsetGtx(maxX, maxY int) layout.Context {
	ops := new(op.Ops)
	return layout.Context{
		Constraints: layout.Constraints{Min: image.Point{}, Max: image.Pt(maxX, maxY)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         ops,
	}
}

func TestUniformInset(t *testing.T) {
	in := UniformInset(unit.Dp(10))
	if in.Top != 10 || in.Bottom != 10 || in.Start != 10 || in.End != 10 {
		t.Errorf("expected all sides = 10, got %+v", in)
	}
}

func TestInsetSizeIncludesPadding(t *testing.T) {
	gtx := newInsetGtx(200, 200)
	in := Inset{Top: 5, Bottom: 7, Start: 3, End: 9}
	dims := in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(50, 40)}
	})
	wantX := 50 + 3 + 9
	wantY := 40 + 5 + 7
	if dims.Size.X != wantX || dims.Size.Y != wantY {
		t.Errorf("expected size (%d,%d), got %v", wantX, wantY, dims.Size)
	}
}

func TestInsetReducesChildConstraints(t *testing.T) {
	gtx := newInsetGtx(100, 100)
	in := Inset{Top: 10, Bottom: 10, Start: 20, End: 30}
	var sawCS layout.Constraints
	in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		sawCS = gtx.Constraints
		return layout.Dimensions{Size: image.Pt(0, 0)}
	})
	// Available space for child along X = 100 - 20 - 30 = 50
	// Available space for child along Y = 100 - 10 - 10 = 80
	if sawCS.Max.X != 50 {
		t.Errorf("expected max.X=50, got %d", sawCS.Max.X)
	}
	if sawCS.Max.Y != 80 {
		t.Errorf("expected max.Y=80, got %d", sawCS.Max.Y)
	}
}

func TestInsetClampsWhenPaddingExceedsConstraints(t *testing.T) {
	// When horizontal padding > max width, max.X clamped to 0.
	gtx := newInsetGtx(10, 10)
	in := Inset{Start: 50, End: 50, Top: 50, Bottom: 50}
	var sawCS layout.Constraints
	in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		sawCS = gtx.Constraints
		return layout.Dimensions{}
	})
	if sawCS.Max.X != 0 {
		t.Errorf("expected max.X=0 after clamp, got %d", sawCS.Max.X)
	}
	if sawCS.Max.Y != 0 {
		t.Errorf("expected max.Y=0 after clamp, got %d", sawCS.Max.Y)
	}
	if sawCS.Min.X > sawCS.Max.X {
		t.Errorf("expected min.X <= max.X, got min=%d max=%d", sawCS.Min.X, sawCS.Max.X)
	}
}

func TestInsetBaselineOffset(t *testing.T) {
	gtx := newInsetGtx(200, 200)
	in := Inset{Top: 5, Bottom: 7, Start: 3, End: 9}
	dims := in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{
			Size:     image.Pt(50, 40),
			Baseline: 12,
		}
	})
	// Baseline should have bottom inset added to it.
	if dims.Baseline != 12+7 {
		t.Errorf("expected baseline=19, got %d", dims.Baseline)
	}
}

func TestInsetZeroPadding(t *testing.T) {
	gtx := newInsetGtx(100, 100)
	in := Inset{}
	dims := in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(40, 20)}
	})
	if dims.Size != image.Pt(40, 20) {
		t.Errorf("expected (40,20) with no padding, got %v", dims.Size)
	}
}

func TestInsetMinConstraintsClampedToMax(t *testing.T) {
	gtx := newInsetGtx(50, 50)
	gtx.Constraints.Min = image.Pt(40, 40)
	in := Inset{Start: 20, End: 20, Top: 20, Bottom: 20}
	var sawCS layout.Constraints
	in.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		sawCS = gtx.Constraints
		return layout.Dimensions{}
	})
	// Max.X = 50 - 40 = 10, so Min.X must be clamped from 40 down to 10.
	if sawCS.Max.X != 10 {
		t.Errorf("expected max.X=10, got %d", sawCS.Max.X)
	}
	if sawCS.Min.X > sawCS.Max.X {
		t.Errorf("expected min.X <= max.X, got min=%d max=%d", sawCS.Min.X, sawCS.Max.X)
	}
}
