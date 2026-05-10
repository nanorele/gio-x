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

func newRRGtx(maxX, maxY int) layout.Context {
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

func TestRigidRowsEmpty(t *testing.T) {
	gtx := newRRGtx(200, 200)
	rr := RigidRows{Axis: layout.Horizontal}
	dims := rr.Layout(gtx)
	if dims.Size.X < 0 || dims.Size.Y < 0 {
		t.Errorf("expected non-negative size, got %v", dims.Size)
	}
}

func TestRigidRowsAllFitOneRow(t *testing.T) {
	gtx := newRRGtx(200, 200)
	rr := RigidRows{Axis: layout.Horizontal}
	calls := 0
	makeChild := func() layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			calls++
			return layout.Dimensions{Size: image.Pt(30, 20)}
		}
	}
	dims := rr.Layout(gtx, makeChild(), makeChild(), makeChild())
	if calls < 3 {
		t.Errorf("expected each child to be measured at least once, got %d", calls)
	}
	if dims.Size.X < 90 {
		t.Errorf("expected combined width >= 90, got %v", dims.Size)
	}
	if dims.Size.Y < 20 {
		t.Errorf("expected height >= 20, got %v", dims.Size)
	}
}

func TestRigidRowsWrapsToNextRow(t *testing.T) {
	// 4 children of 60 in 100-wide -> at least 2 rows.
	gtx := newRRGtx(100, 200)
	rr := RigidRows{Axis: layout.Horizontal}
	makeChild := func() layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(60, 20)}
		}
	}
	dims := rr.Layout(gtx, makeChild(), makeChild(), makeChild(), makeChild())
	if dims.Size.Y < 40 {
		t.Errorf("expected height >= 40 (multiple rows), got %v", dims.Size)
	}
}

func TestRigidRowsOverflowFirstChild(t *testing.T) {
	// A single child that doesn't fit gets placed anyway.
	gtx := newRRGtx(50, 200)
	rr := RigidRows{Axis: layout.Horizontal}
	called := false
	dims := rr.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(200, 30)}
	})
	if !called {
		t.Errorf("expected oversized child to still be measured")
	}
	if dims.Size.Y < 30 {
		t.Errorf("expected at least 30 height, got %v", dims.Size)
	}
}

func TestRigidRowsVerticalAxis(t *testing.T) {
	// Vertical axis: items stack vertically and wrap horizontally.
	gtx := newRRGtx(200, 100)
	rr := RigidRows{Axis: layout.Vertical}
	calls := 0
	mk := func() layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			calls++
			return layout.Dimensions{Size: image.Pt(20, 60)}
		}
	}
	dims := rr.Layout(gtx, mk(), mk(), mk(), mk())
	if calls == 0 {
		t.Errorf("expected children to be measured")
	}
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Errorf("expected positive dims, got %v", dims.Size)
	}
}
