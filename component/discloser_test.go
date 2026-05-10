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

func newDiscloserGtx() layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(image.Pt(100, 100)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Unix(0, 0),
		Locale:      system.Locale{},
		Ops:         &ops,
	}
}

func TestSideConstants(t *testing.T) {
	if materials.Left == materials.Right {
		t.Error("Left should not equal Right")
	}
	if bool(materials.Left) {
		t.Errorf("Left should map to false")
	}
	if !bool(materials.Right) {
		t.Errorf("Right should map to true")
	}
}

func TestDiscloserStateLayoutInitializesDefaults(t *testing.T) {
	var ds materials.DiscloserState
	gtx := newDiscloserGtx()
	dims := ds.Layout(gtx)
	if dims != (layout.Dimensions{}) {
		t.Errorf("DiscloserState.Layout should return zero dimensions, got %v", dims)
	}
	if ds.Duration != 100*time.Millisecond {
		t.Errorf("expected default Duration=100ms, got %v", ds.Duration)
	}
	if ds.State != materials.Invisible {
		t.Errorf("expected default State=Invisible, got %v", ds.State)
	}
}

func TestDiscloserStateLayoutPreservesNonZeroDuration(t *testing.T) {
	ds := materials.DiscloserState{}
	ds.VisibilityAnimation.Duration = 250 * time.Millisecond
	ds.VisibilityAnimation.State = materials.Visible
	gtx := newDiscloserGtx()
	ds.Layout(gtx)
	if ds.Duration != 250*time.Millisecond {
		t.Errorf("expected Duration unchanged at 250ms, got %v", ds.Duration)
	}
	if ds.State != materials.Visible {
		t.Errorf("expected State unchanged at Visible, got %v", ds.State)
	}
}

func TestDiscloserConstructorDefaults(t *testing.T) {
	var ds materials.DiscloserState
	style := materials.Discloser(nil, &ds)
	if style.DiscloserState != &ds {
		t.Errorf("expected DiscloserState pointer to be supplied state")
	}
	if style.Alignment != layout.Middle {
		t.Errorf("expected Alignment=Middle, got %v", style.Alignment)
	}
	// ControlSide defaults to zero (Left).
	if style.ControlSide != materials.Left {
		t.Errorf("expected ControlSide default Left, got %v", style.ControlSide)
	}
}

func TestDiscloserArrowConstructorDefaults(t *testing.T) {
	var ds materials.DiscloserState
	style := materials.Discloser(nil, &ds)
	style.ControlSide = materials.Right

	arrow := materials.DiscloserArrow(nil, style)
	if arrow.State != &ds {
		t.Errorf("expected arrow.State to be supplied state")
	}
	if arrow.Side != materials.Right {
		t.Errorf("expected arrow.Side=Right (inherited from style), got %v", arrow.Side)
	}
	if arrow.Size != unit.Dp(10) {
		t.Errorf("expected default Size=10dp, got %v", arrow.Size)
	}
	expectedColor := color.NRGBA{A: 200}
	if arrow.Color != expectedColor {
		t.Errorf("expected default Color=%v, got %v", expectedColor, arrow.Color)
	}
}

func TestDiscloserArrowWidth(t *testing.T) {
	a := materials.DiscloserArrowStyle{
		Size: unit.Dp(10),
		Margin: layout.Inset{
			Left:  unit.Dp(4),
			Right: unit.Dp(6),
		},
	}
	want := unit.Dp(10) + unit.Dp(4) + unit.Dp(6)
	if got := a.Width(); got != want {
		t.Errorf("Width() = %v, want %v", got, want)
	}
}

func TestDiscloserArrowDetailInsetLeft(t *testing.T) {
	a := materials.DiscloserArrowStyle{
		Size:   unit.Dp(10),
		Margin: layout.UniformInset(unit.Dp(4)),
		Side:   materials.Left,
	}
	inset := a.DetailInset()
	if inset.Left != a.Width() {
		t.Errorf("expected Left=%v, got %v", a.Width(), inset.Left)
	}
	if inset.Right != 0 {
		t.Errorf("expected Right=0 for Left side, got %v", inset.Right)
	}
}

func TestDiscloserArrowDetailInsetRight(t *testing.T) {
	a := materials.DiscloserArrowStyle{
		Size:   unit.Dp(10),
		Margin: layout.UniformInset(unit.Dp(4)),
		Side:   materials.Right,
	}
	inset := a.DetailInset()
	if inset.Right != a.Width() {
		t.Errorf("expected Right=%v, got %v", a.Width(), inset.Right)
	}
	if inset.Left != 0 {
		t.Errorf("expected Left=0 for Right side, got %v", inset.Left)
	}
}

func TestSimpleDiscloserConstructor(t *testing.T) {
	var ds materials.DiscloserState
	sd := materials.SimpleDiscloser(nil, &ds)
	if sd.DiscloserStyle.DiscloserState != &ds {
		t.Errorf("expected SimpleDiscloser to wrap supplied state")
	}
	if sd.DiscloserArrowStyle.State != &ds {
		t.Errorf("expected arrow state to match supplied state")
	}
}

func TestDiscloserStateToggleViaInternalState(t *testing.T) {
	// Confirm that calling ToggleVisibility on the embedded VisibilityAnimation
	// works through the DiscloserState.
	var ds materials.DiscloserState
	gtx := newDiscloserGtx()
	ds.Layout(gtx) // sets defaults: State=Invisible, Duration=100ms

	ds.VisibilityAnimation.ToggleVisibility(gtx.Now)
	if ds.State != materials.Appearing {
		t.Errorf("expected State=Appearing after toggle from Invisible, got %v", ds.State)
	}
}
