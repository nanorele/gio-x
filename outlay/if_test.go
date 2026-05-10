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

func newIfGtx() (layout.Context, *op.Ops) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Constraints: layout.Constraints{Min: image.Point{}, Max: image.Pt(1000, 1000)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         ops,
	}
	return gtx, ops
}

func TestIfLayoutTrue(t *testing.T) {
	gtx, _ := newIfGtx()
	called := false
	dims := If(true).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(50, 30)}
	})
	if !called {
		t.Errorf("expected widget to be called when If is true")
	}
	if dims.Size != image.Pt(50, 30) {
		t.Errorf("expected size (50,30), got %v", dims.Size)
	}
}

func TestIfLayoutFalse(t *testing.T) {
	gtx, _ := newIfGtx()
	called := false
	dims := If(false).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(50, 30)}
	})
	if called {
		t.Errorf("expected widget to not be called when If is false")
	}
	if dims.Size != (image.Point{}) {
		t.Errorf("expected zero size, got %v", dims.Size)
	}
}

func TestIfFlexedTrue(t *testing.T) {
	gtx, _ := newIfGtx()
	called := false
	child := If(true).Flexed(1, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: gtx.Constraints.Min}
	})
	layout.Flex{}.Layout(gtx, child)
	if !called {
		t.Errorf("expected flexed widget to be invoked when If is true")
	}
}

func TestIfFlexedFalse(t *testing.T) {
	gtx, _ := newIfGtx()
	called := false
	child := If(false).Flexed(1, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(100, 100)}
	})
	layout.Flex{}.Layout(gtx, child)
	if called {
		t.Errorf("expected flexed widget to not be invoked when If is false")
	}
}

func TestIfRigidTrue(t *testing.T) {
	gtx, _ := newIfGtx()
	called := false
	child := If(true).Rigid(func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(20, 10)}
	})
	dims := layout.Flex{}.Layout(gtx, child)
	if !called {
		t.Errorf("expected rigid widget to be invoked when If is true")
	}
	if dims.Size.X < 20 {
		t.Errorf("expected at least 20 width, got %v", dims.Size)
	}
}

func TestIfRigidFalse(t *testing.T) {
	gtx, _ := newIfGtx()
	called := false
	child := If(false).Rigid(func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(20, 10)}
	})
	layout.Flex{}.Layout(gtx, child)
	if called {
		t.Errorf("expected rigid widget to not be invoked when If is false")
	}
}

func TestIfEmptyRigid(t *testing.T) {
	gtx, _ := newIfGtx()
	// True branch should produce a rigid child of 10dp.
	dimsT := layout.Flex{}.Layout(gtx, If(true).EmptyRigid(unit.Dp(10)))
	if dimsT.Size.X < 10 {
		t.Errorf("expected width >= 10, got %v", dimsT.Size)
	}

	// False branch should produce a noop rigid.
	gtx2, _ := newIfGtx()
	dimsF := layout.Flex{}.Layout(gtx2, If(false).EmptyRigid(unit.Dp(10)))
	if dimsF.Size.X != 0 {
		t.Errorf("expected width 0 for false branch, got %v", dimsF.Size)
	}
}

func TestIfEmptyRigidHorizontal(t *testing.T) {
	gtx, _ := newIfGtx()
	dims := layout.Flex{}.Layout(gtx, If(true).EmptyRigidHorizontal(unit.Dp(20)))
	if dims.Size.X < 20 {
		t.Errorf("expected width >= 20, got %v", dims.Size)
	}

	gtx2, _ := newIfGtx()
	dimsF := layout.Flex{}.Layout(gtx2, If(false).EmptyRigidHorizontal(unit.Dp(20)))
	if dimsF.Size.X != 0 {
		t.Errorf("expected width 0 for false branch, got %v", dimsF.Size)
	}
}

func TestIfEmptyRigidVertical(t *testing.T) {
	gtx, _ := newIfGtx()
	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx, If(true).EmptyRigidVertical(unit.Dp(15)))
	if dims.Size.Y < 15 {
		t.Errorf("expected height >= 15, got %v", dims.Size)
	}

	gtx2, _ := newIfGtx()
	dimsF := layout.Flex{Axis: layout.Vertical}.Layout(gtx2, If(false).EmptyRigidVertical(unit.Dp(15)))
	if dimsF.Size.Y != 0 {
		t.Errorf("expected height 0 for false branch, got %v", dimsF.Size)
	}
}

func TestIfEmptyFlexed(t *testing.T) {
	gtx, _ := newIfGtx()
	gtx.Constraints.Min = image.Pt(40, 0)
	dims := layout.Flex{}.Layout(gtx, If(true).EmptyFlexed())
	if dims.Size.X < 40 {
		t.Errorf("expected EmptyFlexed to fill axis, got %v", dims.Size)
	}

	gtx2, _ := newIfGtx()
	dimsF := layout.Flex{}.Layout(gtx2, If(false).EmptyFlexed())
	if dimsF.Size.X != 0 {
		t.Errorf("expected EmptyFlexed to be empty for false branch, got %v", dimsF.Size)
	}
}

func TestIfStacked(t *testing.T) {
	gtx, _ := newIfGtx()
	called := false
	dims := layout.Stack{}.Layout(gtx, If(true).Stacked(func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(30, 30)}
	}))
	if !called {
		t.Errorf("expected stacked widget to be invoked when If is true")
	}
	if dims.Size.X < 30 || dims.Size.Y < 30 {
		t.Errorf("expected size >= (30,30), got %v", dims.Size)
	}

	gtx2, _ := newIfGtx()
	called2 := false
	layout.Stack{}.Layout(gtx2, If(false).Stacked(func(gtx layout.Context) layout.Dimensions {
		called2 = true
		return layout.Dimensions{Size: image.Pt(30, 30)}
	}))
	if called2 {
		t.Errorf("expected stacked widget not invoked when If is false")
	}
}

func TestIfExpanded(t *testing.T) {
	gtx, _ := newIfGtx()
	gtx.Constraints.Min = image.Pt(50, 50)
	called := false
	// Stack must include a Stacked sized child or it won't size; combine with expanded.
	layout.Stack{}.Layout(gtx,
		If(true).Expanded(func(gtx layout.Context) layout.Dimensions {
			called = true
			return layout.Dimensions{Size: gtx.Constraints.Min}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(50, 50)}
		}),
	)
	if !called {
		t.Errorf("expected expanded widget to be invoked when If is true")
	}

	gtx2, _ := newIfGtx()
	called2 := false
	layout.Stack{}.Layout(gtx2,
		If(false).Expanded(func(gtx layout.Context) layout.Dimensions {
			called2 = true
			return layout.Dimensions{Size: image.Pt(50, 50)}
		}),
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(20, 20)}
		}),
	)
	if called2 {
		t.Errorf("expected expanded widget not invoked when If is false")
	}
}
