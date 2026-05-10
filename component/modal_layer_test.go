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

// newTestGtx returns a minimal layout.Context suitable for non-rendering tests.
func newTestGtxModal(now time.Time) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(image.Pt(200, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      input.Source{},
		Now:         now,
		Ops:         &ops,
	}
}

func TestNewModalDefaults(t *testing.T) {
	m := materials.NewModal()
	if m == nil {
		t.Fatal("NewModal returned nil")
	}
	if m.Visible() {
		t.Errorf("expected new modal to start invisible, got Visible() = true")
	}
	if m.Animating() {
		t.Errorf("expected new modal to not be animating")
	}
	if m.VisibilityAnimation.Duration <= 0 {
		t.Errorf("expected positive default duration, got %v", m.VisibilityAnimation.Duration)
	}
	if m.Scrim.FinalAlpha == 0 {
		t.Errorf("expected non-zero default scrim alpha")
	}
}

func TestModalLayerLayoutInvisibleNoPanic(t *testing.T) {
	m := materials.NewModal()
	gtx := newTestGtxModal(time.Now())
	th := material.NewTheme()
	dims := m.Layout(gtx, th)
	if dims.Size.X != 0 || dims.Size.Y != 0 {
		t.Errorf("expected empty dims for invisible modal, got %+v", dims.Size)
	}
}

func TestModalLayerWidgetNotInvokedWhenInvisible(t *testing.T) {
	m := materials.NewModal()
	called := false
	m.Widget = func(gtx layout.Context, th *material.Theme, anim *materials.VisibilityAnimation) layout.Dimensions {
		called = true
		return layout.Dimensions{}
	}
	gtx := newTestGtxModal(time.Now())
	th := material.NewTheme()
	_ = m.Layout(gtx, th)
	if called {
		t.Errorf("expected widget not to be called while modal invisible")
	}
}

func TestModalAppearTransitionsState(t *testing.T) {
	m := materials.NewModal()
	now := time.Now()
	m.Appear(now)
	if !m.Visible() {
		t.Errorf("expected modal to be visible after Appear")
	}
}

func TestModalStateShowSetsContentAndAppears(t *testing.T) {
	state := &materials.ModalState{}
	w := func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{}
	}
	now := time.Now()
	state.Show(now, w)

	// Show should trigger Appear (state must no longer be Invisible).
	if !state.Visible() {
		t.Errorf("expected ModalState to be visible after Show")
	}
}

func TestModalStyleLayoutNilContent(t *testing.T) {
	state := &materials.ModalState{}
	th := material.NewTheme()
	style := materials.Modal(th, state)
	gtx := newTestGtxModal(time.Now())
	dims := style.Layout(gtx)
	if dims.Size.X != 0 || dims.Size.Y != 0 {
		t.Errorf("expected empty dims when content is nil and not visible, got %+v", dims.Size)
	}
}

func TestModalConstructorReturnsConfiguredStyle(t *testing.T) {
	state := &materials.ModalState{}
	th := material.NewTheme()
	style := materials.Modal(th, state)
	if style.ModalState != state {
		t.Errorf("expected ModalStyle.ModalState to point to provided state")
	}
	if style.Scrim.ScrimState == nil {
		t.Errorf("expected Scrim ScrimState to be non-nil")
	}
	if style.Scrim.FinalAlpha == 0 {
		t.Errorf("expected non-zero scrim FinalAlpha")
	}
}
