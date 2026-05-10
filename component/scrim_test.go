package component_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"
	"github.com/nanorele/gio/widget/material"

	materials "github.com/nanorele/gio-x/component"
)

func newTestGtxScrim(now time.Time) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(image.Pt(200, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      input.Source{},
		Now:         now,
		Ops:         &ops,
	}
}

func TestScrimLayoutInvisible(t *testing.T) {
	var s materials.Scrim
	s.FinalAlpha = 100
	var anim materials.VisibilityAnimation
	anim.State = materials.Invisible
	gtx := newTestGtxScrim(time.Now())
	th := material.NewTheme()

	// Should produce a valid layout call (Clickable.Layout always called)
	// without panicking. We do not check size precisely as widget.Clickable
	// may use the constraints' min/max.
	dims := s.Layout(gtx, th, &anim)
	if dims.Size.X < 0 || dims.Size.Y < 0 {
		t.Errorf("expected non-negative dims, got %+v", dims.Size)
	}
}

func TestScrimLayoutVisible(t *testing.T) {
	var s materials.Scrim
	s.FinalAlpha = 200
	var anim materials.VisibilityAnimation
	anim.State = materials.Visible
	gtx := newTestGtxScrim(time.Now())
	th := material.NewTheme()
	dims := s.Layout(gtx, th, &anim)
	if dims.Size.X != 200 || dims.Size.Y != 200 {
		t.Errorf("expected dims to fill 200x200 when visible, got %+v", dims.Size)
	}
}

func TestNewScrimDefaults(t *testing.T) {
	th := material.NewTheme()
	state := &materials.ScrimState{}
	style := materials.NewScrim(th, state, 123)
	if style.FinalAlpha != 123 {
		t.Errorf("expected FinalAlpha=123, got %d", style.FinalAlpha)
	}
	if style.ScrimState != state {
		t.Errorf("expected ScrimState pointer to match")
	}
	// Color default should be theme Fg
	if style.Color != th.Fg {
		t.Errorf("expected default color to be theme.Fg, got %+v", style.Color)
	}
}

func TestNewScrimCustomColorViaField(t *testing.T) {
	th := material.NewTheme()
	state := &materials.ScrimState{}
	style := materials.NewScrim(th, state, 50)
	style.Color = color.NRGBA{R: 1, G: 2, B: 3, A: 255}
	if style.Color.R != 1 || style.Color.G != 2 || style.Color.B != 3 {
		t.Errorf("expected configured Color to persist, got %+v", style.Color)
	}
}

func TestScrimStyleLayoutInvisible(t *testing.T) {
	th := material.NewTheme()
	state := &materials.ScrimState{}
	state.VisibilityAnimation.State = materials.Invisible
	style := materials.NewScrim(th, state, 100)
	gtx := newTestGtxScrim(time.Now())
	dims := style.Layout(gtx)
	if dims.Size.X < 0 || dims.Size.Y < 0 {
		t.Errorf("expected non-negative dims, got %+v", dims.Size)
	}
}

func TestScrimStyleLayoutVisible(t *testing.T) {
	th := material.NewTheme()
	state := &materials.ScrimState{}
	state.VisibilityAnimation.State = materials.Visible
	style := materials.NewScrim(th, state, 100)
	gtx := newTestGtxScrim(time.Now())
	dims := style.Layout(gtx)
	if dims.Size.X != 200 || dims.Size.Y != 200 {
		t.Errorf("expected dims to fill 200x200 when visible, got %+v", dims.Size)
	}
}
