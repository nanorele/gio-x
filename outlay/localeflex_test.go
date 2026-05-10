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

func newFlexGtx(min, max image.Point) layout.Context {
	ops := new(op.Ops)
	return layout.Context{
		Constraints: layout.Constraints{Min: min, Max: max},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         ops,
	}
}

// --- pure-helpers ---

func TestMainConstraintHorizontal(t *testing.T) {
	cs := layout.Constraints{Min: image.Pt(10, 20), Max: image.Pt(100, 200)}
	a, b := mainConstraint(layout.Horizontal, cs)
	if a != 10 || b != 100 {
		t.Errorf("expected (10,100), got (%d,%d)", a, b)
	}
}

func TestMainConstraintVertical(t *testing.T) {
	cs := layout.Constraints{Min: image.Pt(10, 20), Max: image.Pt(100, 200)}
	a, b := mainConstraint(layout.Vertical, cs)
	if a != 20 || b != 200 {
		t.Errorf("expected (20,200), got (%d,%d)", a, b)
	}
}

func TestCrossConstraintHorizontal(t *testing.T) {
	cs := layout.Constraints{Min: image.Pt(10, 20), Max: image.Pt(100, 200)}
	a, b := crossConstraint(layout.Horizontal, cs)
	if a != 20 || b != 200 {
		t.Errorf("expected (20,200), got (%d,%d)", a, b)
	}
}

func TestCrossConstraintVertical(t *testing.T) {
	cs := layout.Constraints{Min: image.Pt(10, 20), Max: image.Pt(100, 200)}
	a, b := crossConstraint(layout.Vertical, cs)
	if a != 10 || b != 100 {
		t.Errorf("expected (10,100), got (%d,%d)", a, b)
	}
}

func TestConstraintsBuilderHorizontal(t *testing.T) {
	cs := constraints(layout.Horizontal, 1, 2, 3, 4)
	want := layout.Constraints{Min: image.Pt(1, 3), Max: image.Pt(2, 4)}
	if cs != want {
		t.Errorf("expected %+v, got %+v", want, cs)
	}
}

func TestConstraintsBuilderVertical(t *testing.T) {
	cs := constraints(layout.Vertical, 1, 2, 3, 4)
	want := layout.Constraints{Min: image.Pt(3, 1), Max: image.Pt(4, 2)}
	if cs != want {
		t.Errorf("expected %+v, got %+v", want, cs)
	}
}

// --- FlexChild constructors ---

func TestRigidConstructor(t *testing.T) {
	w := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
	c := Rigid(w)
	if c.flex {
		t.Errorf("expected flex=false")
	}
	if c.weight != 0 {
		t.Errorf("expected weight=0, got %v", c.weight)
	}
	if c.widget == nil {
		t.Errorf("expected widget set")
	}
}

func TestFlexedConstructor(t *testing.T) {
	w := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
	c := Flexed(2.5, w)
	if !c.flex {
		t.Errorf("expected flex=true")
	}
	if c.weight != 2.5 {
		t.Errorf("expected weight=2.5, got %v", c.weight)
	}
	if c.widget == nil {
		t.Errorf("expected widget set")
	}
}

// --- Flex.Layout ---

func TestFlexLayoutEmpty(t *testing.T) {
	gtx := newFlexGtx(image.Point{}, image.Pt(100, 100))
	dims := Flex{}.Layout(gtx)
	// Should not panic; size should fit constraints.
	if dims.Size.X < 0 || dims.Size.Y < 0 {
		t.Errorf("expected non-negative dims, got %v", dims.Size)
	}
}

func TestFlexLayoutTwoRigids(t *testing.T) {
	gtx := newFlexGtx(image.Point{}, image.Pt(200, 100))
	called := [2]bool{}
	dims := Flex{Axis: layout.Horizontal}.Layout(gtx,
		Rigid(func(gtx layout.Context) layout.Dimensions {
			called[0] = true
			return layout.Dimensions{Size: image.Pt(40, 20)}
		}),
		Rigid(func(gtx layout.Context) layout.Dimensions {
			called[1] = true
			return layout.Dimensions{Size: image.Pt(60, 30)}
		}),
	)
	if !called[0] || !called[1] {
		t.Errorf("expected both rigid widgets to be invoked, got %+v", called)
	}
	// Combined main: 100; cross: 30.
	if dims.Size.X < 100 {
		t.Errorf("expected combined main >= 100, got %v", dims.Size)
	}
	if dims.Size.Y < 30 {
		t.Errorf("expected cross >= 30, got %v", dims.Size)
	}
}

func TestFlexLayoutFlexedSplitsRemaining(t *testing.T) {
	// 200 main, two equally-weighted Flexed children should each get ~100.
	gtx := newFlexGtx(image.Point{}, image.Pt(200, 100))
	var widths [2]int
	Flex{Axis: layout.Horizontal}.Layout(gtx,
		Flexed(1, func(gtx layout.Context) layout.Dimensions {
			widths[0] = gtx.Constraints.Max.X
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 10)}
		}),
		Flexed(1, func(gtx layout.Context) layout.Dimensions {
			widths[1] = gtx.Constraints.Max.X
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 10)}
		}),
	)
	// Each should get roughly half (within rounding).
	if widths[0] < 95 || widths[0] > 105 {
		t.Errorf("expected first flexed child width ~100, got %d", widths[0])
	}
	if widths[1] < 95 || widths[1] > 105 {
		t.Errorf("expected second flexed child width ~100, got %d", widths[1])
	}
	if widths[0]+widths[1] != 200 {
		t.Errorf("expected widths to sum to exactly 200, got %d+%d", widths[0], widths[1])
	}
}

func TestFlexLayoutWeightSumDividesSpace(t *testing.T) {
	// Single Flexed weight=1 with WeightSum=4 should get 25% of remaining.
	gtx := newFlexGtx(image.Point{}, image.Pt(200, 100))
	var got int
	Flex{Axis: layout.Horizontal, WeightSum: 4}.Layout(gtx,
		Flexed(1, func(gtx layout.Context) layout.Dimensions {
			got = gtx.Constraints.Max.X
			return layout.Dimensions{Size: image.Pt(gtx.Constraints.Max.X, 10)}
		}),
	)
	if got < 45 || got > 55 {
		t.Errorf("expected child width ~50 (200/4), got %d", got)
	}
}

func TestFlexLayoutVerticalAxis(t *testing.T) {
	gtx := newFlexGtx(image.Point{}, image.Pt(100, 200))
	called := false
	dims := Flex{Axis: layout.Vertical}.Layout(gtx,
		Rigid(func(gtx layout.Context) layout.Dimensions {
			called = true
			return layout.Dimensions{Size: image.Pt(40, 50)}
		}),
	)
	if !called {
		t.Errorf("expected child to be invoked")
	}
	if dims.Size.Y < 50 {
		t.Errorf("expected main (vertical) >= 50, got %v", dims.Size)
	}
}

func TestFlexLayoutAlignmentCross(t *testing.T) {
	gtx := newFlexGtx(image.Point{}, image.Pt(200, 100))
	for _, a := range []layout.Alignment{layout.Start, layout.End, layout.Middle, layout.Baseline} {
		dims := Flex{Axis: layout.Horizontal, Alignment: a}.Layout(gtx,
			Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(40, 20), Baseline: 5}
			}),
			Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(40, 50), Baseline: 5}
			}),
		)
		if dims.Size.Y <= 0 {
			t.Errorf("alignment %v produced bad cross size %v", a, dims.Size)
		}
	}
}

func TestFlexLayoutSpacing(t *testing.T) {
	// Space modes shouldn't crash and should produce dims fitting constraints.
	for _, sp := range []layout.Spacing{
		layout.SpaceEnd,
		layout.SpaceStart,
		layout.SpaceSides,
		layout.SpaceAround,
		layout.SpaceBetween,
		layout.SpaceEvenly,
	} {
		gtx := newFlexGtx(image.Pt(200, 0), image.Pt(200, 100))
		dims := Flex{Axis: layout.Horizontal, Spacing: sp}.Layout(gtx,
			Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(20, 10)}
			}),
			Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(20, 10)}
			}),
		)
		if dims.Size.X > 200 || dims.Size.X < 0 {
			t.Errorf("spacing %v produced bad main size %v", sp, dims.Size)
		}
	}
}

func TestFlexLayoutLTRDoesNotReverse(t *testing.T) {
	// Default locale (zero-value Locale) is not RTL. Ensure children are laid
	// out in their original order: track the order in which widgets are invoked.
	gtx := newFlexGtx(image.Point{}, image.Pt(200, 100))
	order := []int{}
	mk := func(id int) FlexChild {
		return Rigid(func(gtx layout.Context) layout.Dimensions {
			order = append(order, id)
			return layout.Dimensions{Size: image.Pt(20, 10)}
		})
	}
	Flex{Axis: layout.Horizontal}.Layout(gtx, mk(0), mk(1), mk(2))
	if len(order) != 3 || order[0] != 0 || order[1] != 1 || order[2] != 2 {
		t.Errorf("expected order [0 1 2], got %v", order)
	}
}
