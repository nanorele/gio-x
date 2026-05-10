package component_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/nanorele/gio/font/gofont"
	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/text"
	"github.com/nanorele/gio/unit"
	"github.com/nanorele/gio/widget"
	"github.com/nanorele/gio/widget/material"
	"golang.org/x/exp/shiny/materialdesign/icons"

	materials "github.com/nanorele/gio-x/component"
)

func newThemeForTest() *material.Theme {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	return th
}

func newAppBarTestGtx(size image.Point, now time.Time) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         now,
		Locale:      system.Locale{},
		Ops:         &ops,
	}
}

func TestSwapGrounds(t *testing.T) {
	p := material.Palette{
		Bg:         color.NRGBA{R: 1},
		Fg:         color.NRGBA{R: 2},
		ContrastBg: color.NRGBA{R: 3},
		ContrastFg: color.NRGBA{R: 4},
	}
	out := materials.SwapGrounds(p)
	if out.Bg != p.Fg || out.Fg != p.Bg {
		t.Errorf("SwapGrounds did not swap Bg<->Fg: got Bg=%v Fg=%v", out.Bg, out.Fg)
	}
	if out.ContrastBg != p.ContrastFg || out.ContrastFg != p.ContrastBg {
		t.Errorf("SwapGrounds did not swap ContrastBg<->ContrastFg: got %v %v", out.ContrastBg, out.ContrastFg)
	}
	// Should not mutate the input.
	if p.Bg != (color.NRGBA{R: 1}) {
		t.Errorf("SwapGrounds mutated input")
	}
}

func TestSwapPairs(t *testing.T) {
	p := material.Palette{
		Bg:         color.NRGBA{R: 1},
		Fg:         color.NRGBA{R: 2},
		ContrastBg: color.NRGBA{R: 3},
		ContrastFg: color.NRGBA{R: 4},
	}
	out := materials.SwapPairs(p)
	if out.Bg != p.ContrastBg || out.ContrastBg != p.Bg {
		t.Errorf("SwapPairs did not swap Bg<->ContrastBg")
	}
	if out.Fg != p.ContrastFg || out.ContrastFg != p.Fg {
		t.Errorf("SwapPairs did not swap Fg<->ContrastFg")
	}
}

func TestInterpolateExtremes(t *testing.T) {
	a := color.NRGBA{R: 0, G: 0, B: 0, A: 0}
	b := color.NRGBA{R: 100, G: 100, B: 100, A: 100}
	if got := materials.Interpolate(a, b, 0); got != a {
		t.Errorf("Interpolate progress=0: got %v, want %v", got, a)
	}
	if got := materials.Interpolate(a, b, 1); got != b {
		t.Errorf("Interpolate progress=1: got %v, want %v", got, b)
	}
}

func TestSimpleIconButtonDefaults(t *testing.T) {
	var clk widget.Clickable
	icon, err := widget.NewIcon(icons.NavigationMenu)
	if err != nil {
		t.Fatalf("creating icon: %v", err)
	}
	bg := color.NRGBA{R: 0x10}
	fg := color.NRGBA{R: 0x20}
	style := materials.SimpleIconButton(bg, fg, &clk, icon)
	if style.Background != bg {
		t.Errorf("expected Background=%v, got %v", bg, style.Background)
	}
	if style.Color != fg {
		t.Errorf("expected Color=%v, got %v", fg, style.Color)
	}
	if style.Button != &clk {
		t.Errorf("expected Button to be the supplied Clickable")
	}
	if style.Size != unit.Dp(24) {
		t.Errorf("expected Size=24dp, got %v", style.Size)
	}
	expectedInset := layout.UniformInset(unit.Dp(12))
	if style.Inset != expectedInset {
		t.Errorf("expected Inset=%v, got %v", expectedInset, style.Inset)
	}
}

func TestSimpleIconActionWraps(t *testing.T) {
	var clk widget.Clickable
	overflow := materials.OverflowAction{Name: "open", Tag: "tag-1"}
	action := materials.SimpleIconAction(&clk, nil, overflow)
	if action.OverflowAction.Name != "open" {
		t.Errorf("expected name 'open', got %q", action.OverflowAction.Name)
	}
	if action.OverflowAction.Tag != "tag-1" {
		t.Errorf("expected tag 'tag-1', got %v", action.OverflowAction.Tag)
	}
	if action.Layout == nil {
		t.Errorf("expected non-nil Layout function")
	}
}

func TestNewAppBar(t *testing.T) {
	modal := materials.NewModal()
	ab := materials.NewAppBar(modal)
	if ab == nil {
		t.Fatal("NewAppBar returned nil")
	}
	if ab.ModalLayer != modal {
		t.Errorf("expected AppBar.ModalLayer to be the supplied modal")
	}
}

func TestAppBarSetActions(t *testing.T) {
	ab := materials.NewAppBar(materials.NewModal())
	var clk1, clk2 widget.Clickable
	actions := []materials.AppBarAction{
		materials.SimpleIconAction(&clk1, nil, materials.OverflowAction{Name: "a1", Tag: 1}),
		materials.SimpleIconAction(&clk2, nil, materials.OverflowAction{Name: "a2", Tag: 2}),
	}
	overflows := []materials.OverflowAction{
		{Name: "of1", Tag: "x"},
	}
	// Should not panic.
	ab.SetActions(actions, overflows)
	ab.SetContextualActions(actions, overflows)
}

func TestAppBarStartStopContextual(t *testing.T) {
	ab := materials.NewAppBar(materials.NewModal())
	now := time.Unix(0, 0)
	ab.StartContextual(now, "Selected")
	// After StartContextual, ContextualTitle should be set.
	if ab.ContextualTitle != "Selected" {
		t.Errorf("expected ContextualTitle='Selected', got %q", ab.ContextualTitle)
	}
	// Calling again shouldn't change it because already visible.
	ab.StartContextual(now.Add(time.Second), "Other")
	if ab.ContextualTitle != "Selected" {
		t.Errorf("expected ContextualTitle to remain 'Selected', got %q", ab.ContextualTitle)
	}
	// StopContextual should not panic and should leave the bar transitioning out.
	ab.StopContextual(now.Add(2 * time.Second))
}

func TestAppBarToggleContextual(t *testing.T) {
	ab := materials.NewAppBar(materials.NewModal())
	now := time.Unix(0, 0)
	// Toggle from invisible -> contextual.
	ab.ToggleContextual(now, "T1")
	if ab.ContextualTitle != "T1" {
		t.Errorf("expected ContextualTitle='T1' after first toggle, got %q", ab.ContextualTitle)
	}
	// Toggle again should attempt to stop (no panic).
	ab.ToggleContextual(now.Add(time.Second), "T2")
}

func TestAppBarCloseOverflowMenu(t *testing.T) {
	ab := materials.NewAppBar(materials.NewModal())
	// Call without prior open: must not panic.
	ab.CloseOverflowMenu(time.Unix(0, 0))
}

func TestAppBarEventStrings(t *testing.T) {
	if got := (materials.AppBarNavigationClicked{}).String(); got == "" {
		t.Error("AppBarNavigationClicked.String() should not be empty")
	}
	if got := (materials.AppBarContextMenuDismissed{}).String(); got == "" {
		t.Error("AppBarContextMenuDismissed.String() should not be empty")
	}
	if got := (materials.AppBarOverflowActionClicked{Tag: 42}).String(); got == "" {
		t.Error("AppBarOverflowActionClicked.String() should not be empty")
	}
	// Verify they all implement AppBarEvent.
	var _ materials.AppBarEvent = materials.AppBarNavigationClicked{}
	var _ materials.AppBarEvent = materials.AppBarContextMenuDismissed{}
	var _ materials.AppBarEvent = materials.AppBarOverflowActionClicked{}
}

func TestAppBarEventsEmpty(t *testing.T) {
	ab := materials.NewAppBar(materials.NewModal())
	gtx := newAppBarTestGtx(image.Pt(800, 100), time.Unix(0, 0))
	// Without any user interaction, Events should be empty.
	events := ab.Events(gtx)
	if len(events) != 0 {
		t.Errorf("expected 0 events on fresh app bar, got %d", len(events))
	}
}

func TestAppBarLayout(t *testing.T) {
	// This test ensures Layout doesn't panic with a sensible config.
	th := newThemeForTest()
	modal := materials.NewModal()
	ab := materials.NewAppBar(modal)
	ab.Title = "Title"
	ab.NavigationIcon = nil // optional; skip rendering of nav icon

	gtx := newAppBarTestGtx(image.Pt(400, 200), time.Unix(0, 0))
	dims := ab.Layout(gtx, th, "nav", "overflow")
	// AppBar always returns gtx.Constraints.Max as its size (post-Y clamp).
	if dims.Size.X != gtx.Constraints.Max.X {
		t.Errorf("expected width=%d, got %d", gtx.Constraints.Max.X, dims.Size.X)
	}
}

func TestVerticalAnchorPositionConstants(t *testing.T) {
	// Sanity check that Top != Bottom and the type is exposed.
	if materials.Top == materials.Bottom {
		t.Error("Top should not equal Bottom")
	}
}
