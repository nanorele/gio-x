package component_test

import (
	"image"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"
	"github.com/nanorele/gio/widget/material"

	materials "github.com/nanorele/gio-x/component"
)

func newTestGtxTooltip(now time.Time) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(image.Pt(200, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      input.Source{},
		Now:         now,
		Ops:         &ops,
	}
}

func TestMobileTooltipDefaults(t *testing.T) {
	th := material.NewTheme()
	tip := materials.MobileTooltip(th, "hello")
	if tip.Text.Text != "hello" {
		t.Errorf("expected text=hello, got %q", tip.Text.Text)
	}
	if tip.CornerRadius == 0 {
		t.Errorf("expected non-zero CornerRadius")
	}
	if tip.Inset.Top == 0 || tip.Inset.Bottom == 0 || tip.Inset.Left == 0 || tip.Inset.Right == 0 {
		t.Errorf("expected non-zero insets, got %+v", tip.Inset)
	}
	if tip.Bg.A == 0 {
		t.Errorf("expected non-zero background alpha")
	}
	if tip.Text.Color != th.Bg {
		t.Errorf("expected tooltip text color to use theme.Bg")
	}
}

func TestDesktopTooltipDefaults(t *testing.T) {
	th := material.NewTheme()
	tip := materials.DesktopTooltip(th, "world")
	if tip.Text.Text != "world" {
		t.Errorf("expected text=world, got %q", tip.Text.Text)
	}
	if tip.CornerRadius == 0 {
		t.Errorf("expected non-zero CornerRadius")
	}
	if tip.Inset.Left == 0 || tip.Inset.Right == 0 {
		t.Errorf("expected non-zero L/R insets, got %+v", tip.Inset)
	}
}

func TestMobileVsDesktopTooltipInsetSize(t *testing.T) {
	th := material.NewTheme()
	mobile := materials.MobileTooltip(th, "x")
	desktop := materials.DesktopTooltip(th, "x")
	// Mobile tooltip uses larger insets per Material spec.
	if !(mobile.Inset.Top > desktop.Inset.Top) {
		t.Errorf("expected mobile top inset > desktop top inset; mobile=%v desktop=%v", mobile.Inset.Top, desktop.Inset.Top)
	}
	if !(mobile.Inset.Left > desktop.Inset.Left) {
		t.Errorf("expected mobile left inset > desktop left inset; mobile=%v desktop=%v", mobile.Inset.Left, desktop.Inset.Left)
	}
}

func TestInvalidateDeadlineSetTargetActivates(t *testing.T) {
	d := materials.InvalidateDeadline{}
	if d.Active {
		t.Errorf("expected Active=false initially")
	}
	target := time.Now().Add(time.Second)
	d.SetTarget(target)
	if !d.Active {
		t.Errorf("expected Active=true after SetTarget")
	}
	if !d.Target.Equal(target) {
		t.Errorf("expected Target to match input, got %v vs %v", d.Target, target)
	}
}

func TestInvalidateDeadlineClearTarget(t *testing.T) {
	d := materials.InvalidateDeadline{}
	d.SetTarget(time.Now().Add(time.Second))
	d.ClearTarget()
	if d.Active {
		t.Errorf("expected Active=false after ClearTarget")
	}
}

func TestInvalidateDeadlineProcessInactiveReturnsFalse(t *testing.T) {
	d := materials.InvalidateDeadline{}
	gtx := newTestGtxTooltip(time.Now())
	if d.Process(gtx) {
		t.Errorf("expected Process=false when deadline inactive")
	}
}

func TestInvalidateDeadlineProcessBeforeTargetReturnsFalse(t *testing.T) {
	now := time.Unix(1000, 0)
	d := materials.InvalidateDeadline{}
	d.SetTarget(now.Add(time.Second))
	gtx := newTestGtxTooltip(now)
	if d.Process(gtx) {
		t.Errorf("expected Process=false when current time before target")
	}
	if !d.Active {
		t.Errorf("expected deadline still active when target not reached")
	}
}

func TestInvalidateDeadlineProcessAtOrAfterTarget(t *testing.T) {
	now := time.Unix(1000, 0)
	d := materials.InvalidateDeadline{}
	d.SetTarget(now)
	gtx := newTestGtxTooltip(now)
	if !d.Process(gtx) {
		t.Errorf("expected Process=true when current time matches target")
	}
	if d.Active {
		t.Errorf("expected deadline to deactivate after firing")
	}
}

func TestInvalidateDeadlineProcessFiresOnce(t *testing.T) {
	now := time.Unix(1000, 0)
	d := materials.InvalidateDeadline{}
	d.SetTarget(now)
	gtx := newTestGtxTooltip(now)
	if !d.Process(gtx) {
		t.Errorf("expected first Process to fire")
	}
	// Second call should report not active and not fire again.
	if d.Process(newTestGtxTooltip(now.Add(time.Second))) {
		t.Errorf("expected second Process to return false (already fired)")
	}
}

func TestTipAreaLayoutInitializesDefaults(t *testing.T) {
	th := material.NewTheme()
	area := &materials.TipArea{}
	tip := materials.DesktopTooltip(th, "hover me")
	gtx := newTestGtxTooltip(time.Now())

	// Layout should initialize defaults; widget callback should run.
	called := false
	dims := area.Layout(gtx, tip, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: gtx.Constraints.Min}
	})
	if !called {
		t.Errorf("expected wrapped widget to be invoked")
	}
	if dims.Size.X < 0 || dims.Size.Y < 0 {
		t.Errorf("expected non-negative dims, got %+v", dims.Size)
	}

	// Defaults populated.
	if area.HoverDelay == 0 {
		t.Errorf("expected HoverDelay default to be set")
	}
	if area.LongPressDelay == 0 {
		t.Errorf("expected LongPressDelay default to be set")
	}
	if area.LongPressDuration == 0 {
		t.Errorf("expected LongPressDuration default to be set")
	}
	if area.FadeDuration == 0 {
		t.Errorf("expected FadeDuration default to be set")
	}
	if area.VisibilityAnimation.Duration != area.FadeDuration {
		t.Errorf("expected VisibilityAnimation.Duration to match FadeDuration")
	}
}

func TestTipAreaLayoutPreservesUserConfig(t *testing.T) {
	th := material.NewTheme()
	custom := time.Millisecond * 1234
	area := &materials.TipArea{
		HoverDelay:        custom,
		LongPressDelay:    custom,
		LongPressDuration: custom,
		FadeDuration:      custom,
	}
	tip := materials.DesktopTooltip(th, "x")
	gtx := newTestGtxTooltip(time.Now())
	area.Layout(gtx, tip, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{}
	})
	if area.HoverDelay != custom {
		t.Errorf("expected user-set HoverDelay to be preserved")
	}
	if area.LongPressDelay != custom {
		t.Errorf("expected user-set LongPressDelay to be preserved")
	}
	if area.LongPressDuration != custom {
		t.Errorf("expected user-set LongPressDuration to be preserved")
	}
	if area.FadeDuration != custom {
		t.Errorf("expected user-set FadeDuration to be preserved")
	}
}
