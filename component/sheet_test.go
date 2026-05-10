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

func newTestGtxSheet(now time.Time, size image.Point) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      input.Source{},
		Now:         now,
		Ops:         &ops,
	}
}

func TestNewSheetReturnsZeroValue(t *testing.T) {
	s := materials.NewSheet()
	// Sheet is a zero-sized struct; verify the value is comparable to itself.
	if s != materials.NewSheet() {
		t.Errorf("expected NewSheet to return equal values")
	}
}

func TestSheetLayoutVisible(t *testing.T) {
	s := materials.NewSheet()
	size := image.Pt(120, 80)
	gtx := newTestGtxSheet(time.Now(), size)
	th := material.NewTheme()

	var anim materials.VisibilityAnimation
	anim.State = materials.Visible
	anim.Duration = 100 * time.Millisecond

	called := false
	dims := s.Layout(gtx, th, &anim, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: gtx.Constraints.Min}
	})

	if !called {
		t.Errorf("expected sheet content widget to be invoked when visible")
	}
	// Y should equal max constraints; X may shift via animation offset.
	if dims.Size.Y != size.Y {
		t.Errorf("expected dims.Size.Y=%d, got %d", size.Y, dims.Size.Y)
	}
}

func TestSheetLayoutInvokesContentEvenWhenInvisible(t *testing.T) {
	// Sheet does not gate on Visible() itself — that's the caller's job.
	// Verify it consistently invokes the widget callback.
	s := materials.NewSheet()
	gtx := newTestGtxSheet(time.Now(), image.Pt(50, 50))
	th := material.NewTheme()

	var anim materials.VisibilityAnimation
	anim.State = materials.Invisible

	called := false
	s.Layout(gtx, th, &anim, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{}
	})
	if !called {
		t.Errorf("expected sheet to invoke widget regardless of animation state")
	}
}

func TestNewModalSheetDefaults(t *testing.T) {
	modal := materials.NewModal()
	s := materials.NewModalSheet(modal)
	if s == nil {
		t.Fatal("NewModalSheet returned nil")
	}
	if s.Modal != modal {
		t.Errorf("expected ModalSheet.Modal pointer to match input")
	}
	if s.MaxWidth != unit.Dp(400) {
		t.Errorf("expected default MaxWidth=400dp, got %v", s.MaxWidth)
	}
}

func TestModalSheetLayoutModalSetsWidget(t *testing.T) {
	modal := materials.NewModal()
	s := materials.NewModalSheet(modal)
	if modal.Widget != nil {
		t.Errorf("expected modal.Widget to be nil before LayoutModal")
	}
	s.LayoutModal(func(gtx layout.Context, th *material.Theme, anim *materials.VisibilityAnimation) layout.Dimensions {
		return layout.Dimensions{}
	})
	if modal.Widget == nil {
		t.Errorf("expected LayoutModal to set modal.Widget")
	}
}

func TestModalSheetAppearDelegatesToModal(t *testing.T) {
	modal := materials.NewModal()
	s := materials.NewModalSheet(modal)
	now := time.Now()
	if modal.Visible() {
		t.Fatal("expected modal initially invisible")
	}
	s.Appear(now)
	if !modal.Visible() {
		t.Errorf("expected modal to be visible after ModalSheet.Appear")
	}
}

func TestModalSheetDisappearDelegatesToModal(t *testing.T) {
	modal := materials.NewModal()
	s := materials.NewModalSheet(modal)
	now := time.Now()
	s.Appear(now)
	// Wait past animation by setting state directly via another Appear no-op
	// — instead let's just verify Disappear changes state away from Visible.
	modal.VisibilityAnimation.State = materials.Visible // skip animation
	s.Disappear(now)
	if modal.VisibilityAnimation.State == materials.Visible {
		t.Errorf("expected modal state to leave Visible after Disappear")
	}
}

func TestModalSheetToggleVisibilityDelegates(t *testing.T) {
	modal := materials.NewModal()
	s := materials.NewModalSheet(modal)
	if modal.Visible() {
		t.Fatal("modal should start invisible")
	}
	s.ToggleVisibility(time.Now())
	if !modal.Visible() {
		t.Errorf("expected ToggleVisibility from invisible to make modal visible")
	}
}
