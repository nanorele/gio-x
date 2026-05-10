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

func newFlowGtx(maxX, maxY int) layout.Context {
	ops := new(op.Ops)
	return layout.Context{
		Constraints: layout.Constraints{Min: image.Point{}, Max: image.Pt(maxX, maxY)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         ops,
	}
}

// --- helpers for axis math ---

func TestAxisPointHorizontal(t *testing.T) {
	got := axisPoint(layout.Horizontal, 5, 7)
	if got != image.Pt(5, 7) {
		t.Errorf("expected (5,7), got %v", got)
	}
}

func TestAxisPointVertical(t *testing.T) {
	got := axisPoint(layout.Vertical, 5, 7)
	if got != image.Pt(7, 5) {
		t.Errorf("expected (7,5), got %v", got)
	}
}

func TestAxisMain(t *testing.T) {
	if got := axisMain(layout.Horizontal, image.Pt(3, 4)); got != 3 {
		t.Errorf("expected 3, got %d", got)
	}
	if got := axisMain(layout.Vertical, image.Pt(3, 4)); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}
}

func TestAxisCross(t *testing.T) {
	if got := axisCross(layout.Horizontal, image.Pt(3, 4)); got != 4 {
		t.Errorf("expected 4, got %d", got)
	}
	if got := axisCross(layout.Vertical, image.Pt(3, 4)); got != 3 {
		t.Errorf("expected 3, got %d", got)
	}
}

func TestMaxHelper(t *testing.T) {
	if max(2, 5) != 5 {
		t.Errorf("max(2,5) should be 5")
	}
	if max(7, 1) != 7 {
		t.Errorf("max(7,1) should be 7")
	}
}

func TestMinHelper(t *testing.T) {
	if min(2, 5) != 2 {
		t.Errorf("min(2,5) should be 2")
	}
	if min(7, 1) != 1 {
		t.Errorf("min(7,1) should be 1")
	}
}

// --- Flow ---

func TestFlowZeroNumReturnsMin(t *testing.T) {
	gtx := newFlowGtx(200, 200)
	gtx.Constraints.Min = image.Pt(50, 50)
	var f Flow
	dims := f.Layout(gtx, 10, func(gtx layout.Context, i int) layout.Dimensions {
		t.Errorf("expected element callback not invoked when Num=0")
		return layout.Dimensions{}
	})
	if dims.Size != image.Pt(50, 50) {
		t.Errorf("expected dims to be min constraints (50,50), got %v", dims.Size)
	}
}

func TestFlowInvokesElement(t *testing.T) {
	gtx := newFlowGtx(200, 200)
	f := Flow{Num: 2, Axis: layout.Horizontal}

	calls := 0
	indices := map[int]bool{}
	f.Layout(gtx, 4, func(gtx layout.Context, i int) layout.Dimensions {
		calls++
		indices[i] = true
		return layout.Dimensions{Size: image.Pt(20, 20)}
	})
	if calls == 0 {
		t.Errorf("expected element callback to be invoked at least once")
	}
	// Each of the 4 indices should have been visited at least once across the layout passes.
	for i := range 4 {
		if !indices[i] {
			t.Errorf("expected index %d to have been visited", i)
		}
	}
}

func TestFlowAxisCleansList(t *testing.T) {
	// If Flow.Axis matches the internal list axis, Layout should swap the list axis.
	f := Flow{Num: 2, Axis: layout.Horizontal}
	// Force a conflicting state: list.Axis Horizontal matches f.Axis.
	f.list.Axis = layout.Horizontal

	gtx := newFlowGtx(200, 200)
	f.Layout(gtx, 4, func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(20, 20)}
	})
	if f.list.Axis != layout.Vertical {
		t.Errorf("expected list axis to be flipped to vertical, got %v", f.list.Axis)
	}

	f2 := Flow{Num: 2, Axis: layout.Vertical}
	f2.list.Axis = layout.Vertical
	gtx2 := newFlowGtx(200, 200)
	f2.Layout(gtx2, 4, func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(20, 20)}
	})
	if f2.list.Axis != layout.Horizontal {
		t.Errorf("expected list axis to be flipped to horizontal, got %v", f2.list.Axis)
	}
}

// --- FlowWrap ---

func TestFlowWrapZeroItems(t *testing.T) {
	gtx := newFlowGtx(200, 200)
	g := FlowWrap{Axis: layout.Horizontal}
	called := false
	dims := g.Layout(gtx, 0, func(gtx layout.Context, i int) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(10, 10)}
	})
	if called {
		t.Errorf("expected element callback not invoked for 0 items")
	}
	if dims.Size != (image.Point{}) {
		t.Errorf("expected zero size for empty FlowWrap, got %v", dims.Size)
	}
}

func TestFlowWrapSingleItemFits(t *testing.T) {
	gtx := newFlowGtx(200, 200)
	g := FlowWrap{Axis: layout.Horizontal}
	dims := g.Layout(gtx, 1, func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(50, 30)}
	})
	if dims.Size.X < 50 || dims.Size.Y < 30 {
		t.Errorf("expected dims to encompass item, got %v", dims.Size)
	}
}

func TestFlowWrapMultipleHorizontal(t *testing.T) {
	// All 4 items 30x10 fit in a 200-wide row -> mainSize ~120, crossSize ~10.
	gtx := newFlowGtx(200, 200)
	g := FlowWrap{Axis: layout.Horizontal}
	dims := g.Layout(gtx, 4, func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(30, 10)}
	})
	if dims.Size.X < 120 {
		t.Errorf("expected combined width ~120 (4*30), got %v", dims.Size)
	}
	// cross size shouldn't be too large since they all fit on one row
	if dims.Size.Y > 30 {
		t.Errorf("expected cross height to be modest, got %v", dims.Size)
	}
}

func TestFlowWrapWrapsToNextRow(t *testing.T) {
	// 5 items of 60 on a 100-wide row should wrap.
	gtx := newFlowGtx(100, 200)
	g := FlowWrap{Axis: layout.Horizontal}
	dims := g.Layout(gtx, 5, func(gtx layout.Context, i int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(60, 10)}
	})
	// Cross axis should accommodate multiple rows.
	if dims.Size.Y < 20 {
		t.Errorf("expected cross size >= 20 due to wrapping, got %v", dims.Size)
	}
}

func TestFlowWrapVertical(t *testing.T) {
	// Layout vertically: items stack vertically up to maxY=100.
	gtx := newFlowGtx(200, 100)
	g := FlowWrap{Axis: layout.Vertical}
	calls := 0
	g.Layout(gtx, 3, func(gtx layout.Context, i int) layout.Dimensions {
		calls++
		return layout.Dimensions{Size: image.Pt(20, 30)}
	})
	if calls == 0 {
		t.Errorf("expected at least one callback for vertical FlowWrap")
	}
}

func TestFlowWrapAlignmentNoPanic(t *testing.T) {
	// Each alignment should not panic.
	for _, a := range []layout.Alignment{layout.Start, layout.End, layout.Middle, layout.Baseline} {
		gtx := newFlowGtx(200, 200)
		g := FlowWrap{Axis: layout.Horizontal, Alignment: a}
		dims := g.Layout(gtx, 3, func(gtx layout.Context, i int) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(40, 20), Baseline: 5}
		})
		if dims.Size.X < 0 || dims.Size.Y < 0 {
			t.Errorf("alignment %v produced bad dims %v", a, dims.Size)
		}
	}
}
