package component_test

import (
	"image"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"

	materials "github.com/nanorele/gio-x/component"
)

func newTestGtxResize() layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(image.Pt(200, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      input.Source{},
		Now:         time.Now(),
		Ops:         &ops,
	}
}

func TestResizeZeroValueFields(t *testing.T) {
	rs := materials.Resize{}
	if rs.Axis != layout.Horizontal {
		t.Errorf("expected zero-value Axis to equal Horizontal, got %v", rs.Axis)
	}
	if rs.Ratio != 0 {
		t.Errorf("expected zero-value Ratio=0, got %v", rs.Ratio)
	}
}

func TestResizeRatioPersistsHorizontal(t *testing.T) {
	rs := materials.Resize{Axis: layout.Horizontal, Ratio: 0.5}
	gtx := newTestGtxResize()
	w := func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}
	rs.Layout(gtx, w, w, w)
	// Without dragging, Ratio should remain unchanged (no change in float.Pos).
	if rs.Ratio != 0.5 {
		t.Errorf("expected ratio to remain 0.5 with no drag, got %v", rs.Ratio)
	}
}

func TestResizeRatioPersistsVertical(t *testing.T) {
	rs := materials.Resize{Axis: layout.Vertical, Ratio: 0.25}
	gtx := newTestGtxResize()
	w := func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}
	rs.Layout(gtx, w, w, w)
	if rs.Ratio != 0.25 {
		t.Errorf("expected ratio 0.25 to be preserved, got %v", rs.Ratio)
	}
}

func TestResizeMultipleLayoutCallsStable(t *testing.T) {
	rs := materials.Resize{Axis: layout.Horizontal, Ratio: 0.7}
	w := func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: gtx.Constraints.Min}
	}
	for range 5 {
		gtx := newTestGtxResize()
		rs.Layout(gtx, w, w, w)
	}
	if rs.Ratio < 0 || rs.Ratio > 1 {
		t.Errorf("expected ratio to remain within [0,1], got %v", rs.Ratio)
	}
}
