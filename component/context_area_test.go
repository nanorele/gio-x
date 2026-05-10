package component_test

import (
	"image"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"

	materials "github.com/nanorele/gio-x/component"
)

func newCtxAreaGtx(size image.Point, now time.Time) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Constraints{
			Min: image.Point{},
			Max: size,
		},
		Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source: (&input.Router{}).Source(),
		Now:    now,
		Locale: system.Locale{},
		Ops:    &ops,
	}
}

func TestContextAreaInitiallyInactive(t *testing.T) {
	var c materials.ContextArea
	if c.Active() {
		t.Errorf("expected fresh ContextArea to be inactive")
	}
}

func TestContextAreaDismiss(t *testing.T) {
	var c materials.ContextArea
	// Dismiss on inactive should not panic and should set Dismissed flag.
	c.Dismiss()
	if c.Active() {
		t.Errorf("expected ContextArea to be inactive after Dismiss")
	}
	if !c.Dismissed() {
		t.Errorf("expected Dismissed() = true after Dismiss")
	}
	// Dismissed is single-use: subsequent calls should return false.
	if c.Dismissed() {
		t.Errorf("expected second Dismissed() call to return false")
	}
}

func TestContextAreaActivatedFlagInitiallyFalse(t *testing.T) {
	var c materials.ContextArea
	if c.Activated() {
		t.Errorf("expected fresh ContextArea Activated()=false")
	}
}

func TestContextAreaUpdateNoEvents(t *testing.T) {
	var c materials.ContextArea
	gtx := newCtxAreaGtx(image.Pt(200, 200), time.Unix(0, 0))
	// Update without any pending events should be a safe no-op.
	c.Update(gtx)
	if c.Active() {
		t.Errorf("expected ContextArea to remain inactive after no-op Update")
	}
}

func TestContextAreaUpdateActivationDefaultsToSecondary(t *testing.T) {
	// After running Update once, the Activation should be set to its default
	// (pointer.ButtonSecondary, which is non-zero).
	var c materials.ContextArea
	gtx := newCtxAreaGtx(image.Pt(200, 200), time.Unix(0, 0))
	c.Update(gtx)
	if c.Activation == 0 {
		t.Errorf("expected Activation to be defaulted (non-zero) after first Update")
	}
}

func TestContextAreaLayoutWhenInactive(t *testing.T) {
	var c materials.ContextArea
	gtx := newCtxAreaGtx(image.Pt(200, 200), time.Unix(0, 0))
	called := 0
	dims := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		called++
		return layout.Dimensions{Size: image.Pt(50, 50)}
	})
	// When inactive, contextual widget should NOT be invoked.
	if called != 0 {
		t.Errorf("expected contextual widget not to be laid out while inactive, called %d times", called)
	}
	// Returned dimensions should match gtx.Constraints.Min (which is zero here).
	if dims.Size != (image.Point{}) {
		t.Errorf("expected dims.Size=zero (matches Min), got %v", dims.Size)
	}
}

func TestContextAreaLayoutDoesNotPanicWithMinSize(t *testing.T) {
	var c materials.ContextArea
	// Use non-zero Min size; ensure Layout returns Min.
	var ops op.Ops
	gtx := layout.Context{
		Constraints: layout.Constraints{
			Min: image.Pt(60, 70),
			Max: image.Pt(200, 200),
		},
		Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source: (&input.Router{}).Source(),
		Now:    time.Unix(0, 0),
		Locale: system.Locale{},
		Ops:    &ops,
	}
	dims := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(10, 10)}
	})
	if dims.Size != gtx.Constraints.Min {
		t.Errorf("expected dims.Size=%v, got %v", gtx.Constraints.Min, dims.Size)
	}
}

func TestContextAreaUpdateIdempotentSameNow(t *testing.T) {
	var c materials.ContextArea
	gtx := newCtxAreaGtx(image.Pt(200, 200), time.Unix(123, 0))
	c.Update(gtx)
	// Second call with the same gtx.Now should be a no-op (early return).
	// Verify by ensuring nothing odd happens on a repeat call.
	c.Update(gtx)
	if c.Active() {
		t.Errorf("expected still inactive after duplicate Update")
	}
}

func TestContextAreaPositionHintField(t *testing.T) {
	// PositionHint is a public, settable field; ensure it can be set & read.
	var c materials.ContextArea
	c.PositionHint = layout.SE
	if c.PositionHint != layout.SE {
		t.Errorf("expected PositionHint=SE, got %v", c.PositionHint)
	}
}

func TestContextAreaAbsolutePositionField(t *testing.T) {
	var c materials.ContextArea
	c.AbsolutePosition = true
	if !c.AbsolutePosition {
		t.Errorf("expected AbsolutePosition=true after assignment")
	}
}
