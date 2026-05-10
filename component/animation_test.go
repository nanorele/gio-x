package component_test

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"

	materials "github.com/nanorele/gio-x/component"
)

// gtxAt returns a layout.Context whose `Now` field is the supplied time.
func gtxAt(now time.Time) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(image.Pt(100, 100)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         now,
		Locale:      system.Locale{},
		Ops:         &ops,
	}
}

func TestVisibilityAnimationStateString(t *testing.T) {
	for _, tc := range []struct {
		state materials.VisibilityAnimationState
		want  string
	}{
		{materials.Visible, "visible"},
		{materials.Disappearing, "disappearing"},
		{materials.Appearing, "appearing"},
		{materials.Invisible, "invisible"},
		{materials.VisibilityAnimationState(99), "invalid VisibilityAnimationState"},
	} {
		if got := tc.state.String(); got != tc.want {
			t.Errorf("State(%d).String() = %q, want %q", tc.state, got, tc.want)
		}
	}
}

func TestVisibilityAnimationVisibleHelper(t *testing.T) {
	// Visible() returns true for any state EXCEPT Invisible.
	for _, tc := range []struct {
		state materials.VisibilityAnimationState
		want  bool
	}{
		{materials.Visible, true},
		{materials.Appearing, true},
		{materials.Disappearing, true},
		{materials.Invisible, false},
	} {
		v := materials.VisibilityAnimation{State: tc.state}
		if got := v.Visible(); got != tc.want {
			t.Errorf("State=%v Visible() = %v, want %v", tc.state, got, tc.want)
		}
	}
}

func TestVisibilityAnimationAnimating(t *testing.T) {
	for _, tc := range []struct {
		state materials.VisibilityAnimationState
		want  bool
	}{
		{materials.Visible, false},
		{materials.Invisible, false},
		{materials.Appearing, true},
		{materials.Disappearing, true},
	} {
		v := materials.VisibilityAnimation{State: tc.state}
		if got := v.Animating(); got != tc.want {
			t.Errorf("State=%v Animating() = %v, want %v", tc.state, got, tc.want)
		}
	}
}

func TestVisibilityAnimationAppearFromInvisible(t *testing.T) {
	now := time.Unix(1000, 0)
	v := materials.VisibilityAnimation{State: materials.Invisible}
	v.Appear(now)
	if v.State != materials.Appearing {
		t.Fatalf("expected state Appearing, got %v", v.State)
	}
	if !v.Started.Equal(now) {
		t.Fatalf("expected Started=%v, got %v", now, v.Started)
	}
}

func TestVisibilityAnimationAppearWhenVisibleNoOp(t *testing.T) {
	now := time.Unix(1000, 0)
	v := materials.VisibilityAnimation{State: materials.Visible}
	v.Appear(now)
	if v.State != materials.Visible {
		t.Fatalf("expected state to remain Visible, got %v", v.State)
	}
	if !v.Started.IsZero() {
		t.Fatalf("expected Started to remain zero, got %v", v.Started)
	}
}

func TestVisibilityAnimationAppearWhileAnimatingNoOp(t *testing.T) {
	v := materials.VisibilityAnimation{State: materials.Appearing}
	original := time.Unix(500, 0)
	v.Started = original
	v.Appear(time.Unix(1000, 0))
	if !v.Started.Equal(original) {
		t.Fatalf("expected Started to remain %v while animating, got %v", original, v.Started)
	}
}

func TestVisibilityAnimationDisappearFromVisible(t *testing.T) {
	now := time.Unix(1000, 0)
	v := materials.VisibilityAnimation{State: materials.Visible}
	v.Disappear(now)
	if v.State != materials.Disappearing {
		t.Fatalf("expected state Disappearing, got %v", v.State)
	}
	if !v.Started.Equal(now) {
		t.Fatalf("expected Started=%v, got %v", now, v.Started)
	}
}

func TestVisibilityAnimationDisappearWhenInvisibleNoOp(t *testing.T) {
	v := materials.VisibilityAnimation{State: materials.Invisible}
	v.Disappear(time.Unix(1000, 0))
	if v.State != materials.Invisible {
		t.Fatalf("expected state to remain Invisible, got %v", v.State)
	}
}

func TestVisibilityAnimationToggleVisibility(t *testing.T) {
	now := time.Unix(1000, 0)

	// Start invisible, expect to begin appearing.
	v := materials.VisibilityAnimation{State: materials.Invisible}
	v.ToggleVisibility(now)
	if v.State != materials.Appearing {
		t.Fatalf("toggle from invisible: expected Appearing, got %v", v.State)
	}

	// Start visible, expect to begin disappearing.
	v = materials.VisibilityAnimation{State: materials.Visible}
	v.ToggleVisibility(now)
	if v.State != materials.Disappearing {
		t.Fatalf("toggle from visible: expected Disappearing, got %v", v.State)
	}
}

func TestVisibilityAnimationRevealedVisible(t *testing.T) {
	v := materials.VisibilityAnimation{State: materials.Visible, Duration: time.Second}
	gtx := gtxAt(time.Unix(1000, 0))
	if got := v.Revealed(gtx); got != 1 {
		t.Fatalf("Visible: expected 1, got %v", got)
	}
}

func TestVisibilityAnimationRevealedInvisible(t *testing.T) {
	v := materials.VisibilityAnimation{State: materials.Invisible, Duration: time.Second}
	gtx := gtxAt(time.Unix(1000, 0))
	if got := v.Revealed(gtx); got != 0 {
		t.Fatalf("Invisible: expected 0, got %v", got)
	}
}

func TestVisibilityAnimationRevealedAppearingMidway(t *testing.T) {
	start := time.Unix(0, 0)
	v := materials.VisibilityAnimation{
		State:    materials.Appearing,
		Duration: time.Second,
		Started:  start,
	}
	// Halfway through.
	gtx := gtxAt(start.Add(500 * time.Millisecond))
	got := v.Revealed(gtx)
	if got < 0.4 || got > 0.6 {
		t.Fatalf("Appearing midway: expected ~0.5, got %v", got)
	}
}

func TestVisibilityAnimationRevealedDisappearingMidway(t *testing.T) {
	start := time.Unix(0, 0)
	v := materials.VisibilityAnimation{
		State:    materials.Disappearing,
		Duration: time.Second,
		Started:  start,
	}
	gtx := gtxAt(start.Add(500 * time.Millisecond))
	got := v.Revealed(gtx)
	if got < 0.4 || got > 0.6 {
		t.Fatalf("Disappearing midway: expected ~0.5, got %v", got)
	}
}

func TestVisibilityAnimationAppearingTransitionsToVisible(t *testing.T) {
	start := time.Unix(0, 0)
	v := materials.VisibilityAnimation{
		State:    materials.Appearing,
		Duration: time.Second,
		Started:  start,
	}
	// Past the end.
	gtx := gtxAt(start.Add(2 * time.Second))
	got := v.Revealed(gtx)
	if v.State != materials.Visible {
		t.Fatalf("expected state to become Visible after duration, got %v", v.State)
	}
	if got != 1 {
		t.Fatalf("expected Revealed to be 1 after transition to Visible, got %v", got)
	}
}

func TestVisibilityAnimationDisappearingTransitionsToInvisible(t *testing.T) {
	start := time.Unix(0, 0)
	v := materials.VisibilityAnimation{
		State:    materials.Disappearing,
		Duration: time.Second,
		Started:  start,
	}
	gtx := gtxAt(start.Add(2 * time.Second))
	got := v.Revealed(gtx)
	if v.State != materials.Invisible {
		t.Fatalf("expected state to become Invisible after duration, got %v", v.State)
	}
	if got != 0 {
		t.Fatalf("expected Revealed to be 0 after transition to Invisible, got %v", got)
	}
}

func TestVisibilityAnimationRevealedDefaultDuration(t *testing.T) {
	// Starting with zero duration should default to one second on first call.
	start := time.Unix(0, 0)
	v := materials.VisibilityAnimation{
		State:   materials.Appearing,
		Started: start,
	}
	gtx := gtxAt(start.Add(500 * time.Millisecond))
	_ = v.Revealed(gtx)
	if v.Duration != time.Second {
		t.Fatalf("expected default Duration to be 1s, got %v", v.Duration)
	}
}

func TestVisibilityAnimationStringRepresentation(t *testing.T) {
	v := materials.VisibilityAnimation{
		State:    materials.Visible,
		Duration: time.Second,
		Started:  time.Unix(0, 0),
	}
	gtx := gtxAt(time.Unix(0, 0))
	s := v.String(gtx)
	// Should contain its fields.
	for _, sub := range []string{"State:", "Revealed:", "Duration:", "Started:"} {
		if !strings.Contains(s, sub) {
			t.Errorf("String() output %q missing substring %q", s, sub)
		}
	}
}

// ---------- Progress tests ----------

func TestProgressDirectionString(t *testing.T) {
	if materials.Forward.String() != "forward" {
		t.Errorf("Forward.String() = %q", materials.Forward.String())
	}
	if materials.Reverse.String() != "reverse" {
		t.Errorf("Reverse.String() = %q", materials.Reverse.String())
	}
	if materials.ProgressDirection(99).String() != "unknown" {
		t.Errorf("unknown direction expected 'unknown'")
	}
}

func TestProgressZeroValue(t *testing.T) {
	var p materials.Progress
	if p.Started() {
		t.Errorf("zero-value Progress should not be started")
	}
	if p.Progress() != 0 {
		t.Errorf("zero-value Progress() = %v, want 0", p.Progress())
	}
	if p.Direction() != materials.Forward {
		t.Errorf("zero-value Direction() = %v, want Forward", p.Direction())
	}
}

func TestProgressStartForward(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Forward, time.Second)
	if !p.Started() {
		t.Fatalf("expected Started after Start")
	}
	if p.Direction() != materials.Forward {
		t.Fatalf("expected Forward direction, got %v", p.Direction())
	}
	// Right at the start, progress should be 0.
	if p.Progress() != 0 {
		t.Fatalf("expected Progress=0 at start, got %v", p.Progress())
	}
}

func TestProgressStartReverse(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Reverse, time.Second)
	if !p.Started() {
		t.Fatalf("expected Started after Start")
	}
	if p.Direction() != materials.Reverse {
		t.Fatalf("expected Reverse direction, got %v", p.Direction())
	}
	// Right at start in reverse, progress is 1.
	if p.Progress() != 1 {
		t.Fatalf("expected Progress=1 at reverse start, got %v", p.Progress())
	}
}

func TestProgressStartIgnoredWhileActive(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Forward, time.Second)
	// Try to start again with new params; should be a no-op.
	p.Start(begin.Add(time.Hour), materials.Reverse, 5*time.Second)
	if p.Direction() != materials.Forward {
		t.Fatalf("expected direction unchanged (Forward), got %v", p.Direction())
	}
}

func TestProgressUpdateForward(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Forward, time.Second)
	p.Update(begin.Add(500 * time.Millisecond))
	got := p.Progress()
	if got < 0.4 || got > 0.6 {
		t.Fatalf("expected progress ~0.5, got %v", got)
	}
	if p.Absolute() != got {
		t.Fatalf("expected Absolute() = Progress() for Forward, got %v vs %v", p.Absolute(), got)
	}
}

func TestProgressUpdateReverse(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Reverse, time.Second)
	p.Update(begin.Add(500 * time.Millisecond))
	got := p.Progress()
	if got < 0.4 || got > 0.6 {
		t.Fatalf("expected progress ~0.5, got %v", got)
	}
	// Absolute for Reverse is 1 - Progress().
	if abs := p.Absolute(); abs < 0.4 || abs > 0.6 {
		t.Fatalf("expected Absolute() ~0.5 for Reverse halfway, got %v", abs)
	}
}

func TestProgressFinishedForward(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Forward, time.Second)
	p.Update(begin.Add(2 * time.Second))
	if !p.Finished() {
		t.Fatalf("expected Finished after duration elapsed (forward)")
	}
	// A subsequent Update past finish should call Stop internally.
	p.Update(begin.Add(3 * time.Second))
	if p.Started() {
		t.Fatalf("expected progress to stop after a post-finish Update")
	}
}

func TestProgressFinishedReverse(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Reverse, time.Second)
	p.Update(begin.Add(2 * time.Second))
	if !p.Finished() {
		t.Fatalf("expected Finished after duration elapsed (reverse)")
	}
	// A subsequent Update past finish should call Stop internally.
	p.Update(begin.Add(3 * time.Second))
	if p.Started() {
		t.Fatalf("expected progress to stop after a post-finish Update")
	}
}

func TestProgressClampsToZeroOne(t *testing.T) {
	// We can't poke private fields directly, but we can verify the public
	// observable: after Start in Forward and never updating, Progress() is
	// 0; in Reverse, Progress() is 1. Both within bounds.
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Forward, time.Second)
	if v := p.Progress(); v < 0 || v > 1 {
		t.Fatalf("Progress() %v out of [0,1]", v)
	}
}

func TestProgressStop(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Forward, time.Second)
	p.Stop()
	if p.Started() {
		t.Fatalf("expected Started=false after Stop")
	}
}

func TestProgressReset(t *testing.T) {
	var p materials.Progress
	begin := time.Unix(0, 0)
	p.Start(begin, materials.Forward, time.Second)
	p.Update(begin.Add(500 * time.Millisecond))
	p.Reset()
	// Reset should put forward back at 0.
	if p.Progress() != 0 {
		t.Fatalf("expected Progress=0 after Reset (forward), got %v", p.Progress())
	}
}
