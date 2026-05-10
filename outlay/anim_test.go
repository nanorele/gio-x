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

// newGtxAt builds a layout.Context with a specified "now" time and unit constraints.
func newGtxAt(now time.Time, ops *op.Ops) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(image.Pt(100, 100)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         now,
		Locale:      system.Locale{},
		Ops:         ops,
	}
}

func TestAnimationProgressZeroDuration(t *testing.T) {
	var a Animation
	var ops op.Ops
	gtx := newGtxAt(time.Unix(100, 0), &ops)

	if got := a.Progress(gtx); got != 0 {
		t.Errorf("expected progress 0 for zero-duration animation, got %v", got)
	}
}

func TestAnimationProgressBeforeStart(t *testing.T) {
	var a Animation
	a.SetDuration(100 * time.Millisecond)
	start := time.Unix(100, 0)
	a.Start(start)

	var ops op.Ops
	// "Now" exactly at start: progressDur is 0 -> progress is 0
	gtx := newGtxAt(start, &ops)
	if got := a.Progress(gtx); got != 0 {
		t.Errorf("expected progress 0 at start time, got %v", got)
	}
}

func TestAnimationProgressMidway(t *testing.T) {
	var a Animation
	a.SetDuration(100 * time.Millisecond)
	start := time.Unix(100, 0)
	a.Start(start)

	var ops op.Ops
	gtx := newGtxAt(start.Add(50*time.Millisecond), &ops)
	got := a.Progress(gtx)
	if got < 0.49 || got > 0.51 {
		t.Errorf("expected progress ~0.5 midway, got %v", got)
	}
}

func TestAnimationProgressPastEnd(t *testing.T) {
	var a Animation
	a.SetDuration(100 * time.Millisecond)
	start := time.Unix(100, 0)
	a.Start(start)

	var ops op.Ops
	gtx := newGtxAt(start.Add(200*time.Millisecond), &ops)
	if got := a.Progress(gtx); got != 1 {
		t.Errorf("expected progress 1 past end, got %v", got)
	}
}

func TestAnimationAnimating(t *testing.T) {
	var a Animation

	var ops op.Ops
	// With zero duration, never animating.
	gtx := newGtxAt(time.Unix(100, 0), &ops)
	if a.Animating(gtx) {
		t.Errorf("expected zero-duration animation to not be animating")
	}

	a.SetDuration(100 * time.Millisecond)
	start := time.Unix(100, 0)
	a.Start(start)

	// During the animation window: animating.
	gtx = newGtxAt(start.Add(50*time.Millisecond), &ops)
	if !a.Animating(gtx) {
		t.Errorf("expected animation to be animating mid-duration")
	}

	// Past the end: not animating.
	gtx = newGtxAt(start.Add(200*time.Millisecond), &ops)
	if a.Animating(gtx) {
		t.Errorf("expected animation to not be animating past end")
	}
}

func TestAnimationStartAndSetDuration(t *testing.T) {
	var a Animation
	now := time.Unix(42, 0)
	a.Start(now)
	if !a.StartTime.Equal(now) {
		t.Errorf("expected StartTime to equal %v, got %v", now, a.StartTime)
	}

	a.SetDuration(250 * time.Millisecond)
	if a.Duration != 250*time.Millisecond {
		t.Errorf("expected Duration to be 250ms, got %v", a.Duration)
	}
}
