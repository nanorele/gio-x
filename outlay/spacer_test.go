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

// newSpacerGtx returns a layout.Context useful for spacer/flex layout tests.
func newSpacerGtx(min, max image.Point) (layout.Context, *op.Ops) {
	ops := new(op.Ops)
	gtx := layout.Context{
		Constraints: layout.Constraints{Min: min, Max: max},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         ops,
	}
	return gtx, ops
}

func TestSpacerLayoutSize(t *testing.T) {
	gtx, _ := newSpacerGtx(image.Point{}, image.Pt(1000, 1000))
	dims := Spacer(20).Layout(gtx)
	if dims.Size.X != 20 || dims.Size.Y != 20 {
		t.Errorf("expected (20,20), got %v", dims.Size)
	}
}

func TestSpacerLayoutZero(t *testing.T) {
	gtx, _ := newSpacerGtx(image.Point{}, image.Pt(1000, 1000))
	dims := Spacer(0).Layout(gtx)
	if dims.Size.X != 0 || dims.Size.Y != 0 {
		t.Errorf("expected (0,0), got %v", dims.Size)
	}
}

func TestSpaceWidget(t *testing.T) {
	w := Space(15)
	if w == nil {
		t.Fatal("Space returned nil widget")
	}
	gtx, _ := newSpacerGtx(image.Point{}, image.Pt(1000, 1000))
	dims := w(gtx)
	if dims.Size.X != 15 || dims.Size.Y != 15 {
		t.Errorf("expected (15,15), got %v", dims.Size)
	}
}

func TestEmptyRigidNonNil(t *testing.T) {
	// We can't introspect FlexChild directly; just confirm calls don't panic
	// and that they can be used inside a layout.Flex.
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("EmptyRigid layout panicked: %v", r)
		}
	}()
	gtx, _ := newSpacerGtx(image.Point{}, image.Pt(1000, 1000))
	dims := layout.Flex{}.Layout(gtx, EmptyRigid(10))
	if dims.Size.X < 10 {
		t.Errorf("expected at least 10 along main axis, got %v", dims.Size)
	}
}

func TestEmptyRigidHorizontal(t *testing.T) {
	gtx, _ := newSpacerGtx(image.Point{}, image.Pt(1000, 1000))
	dims := layout.Flex{}.Layout(gtx, EmptyRigidHorizontal(25))
	if dims.Size.X < 25 {
		t.Errorf("expected width >= 25, got %v", dims.Size)
	}
}

func TestEmptyRigidVertical(t *testing.T) {
	gtx, _ := newSpacerGtx(image.Point{}, image.Pt(1000, 1000))
	dims := layout.Flex{Axis: layout.Vertical}.Layout(gtx, EmptyRigidVertical(35))
	if dims.Size.Y < 35 {
		t.Errorf("expected height >= 35, got %v", dims.Size)
	}
}

func TestEmptyFlexedConsumesSpace(t *testing.T) {
	gtx, _ := newSpacerGtx(image.Pt(50, 50), image.Pt(100, 100))
	// EmptyFlexed with weight 1 should consume all remaining horizontal space.
	dims := layout.Flex{Axis: layout.Horizontal}.Layout(gtx, EmptyFlexed())
	if dims.Size.X < 50 {
		t.Errorf("expected EmptyFlexed to fill main axis, got %v", dims.Size)
	}
}
