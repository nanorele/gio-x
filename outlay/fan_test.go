package outlay

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"
)

func newFanGtx() layout.Context {
	ops := new(op.Ops)
	return layout.Context{
		Constraints: layout.Exact(image.Pt(200, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         ops,
	}
}

func TestFanItemConstructor(t *testing.T) {
	w := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
	it := Item(true, w)
	if !it.Elevate {
		t.Errorf("expected Elevate=true")
	}
	if it.W == nil {
		t.Errorf("expected widget to be set")
	}

	it2 := Item(false, w)
	if it2.Elevate {
		t.Errorf("expected Elevate=false")
	}
}

func TestFanFullWidthRadiansDefault(t *testing.T) {
	var f Fan
	got := f.fullWidthRadians()
	want := float32(math.Pi / 2)
	if got != want {
		t.Errorf("expected default full width %v, got %v", want, got)
	}
}

func TestFanFullWidthRadiansCustom(t *testing.T) {
	f := Fan{WidthRadians: math.Pi}
	if got := f.fullWidthRadians(); got != math.Pi {
		t.Errorf("expected custom width %v, got %v", float32(math.Pi), got)
	}
}

func TestFanOffsetRadiansDefault(t *testing.T) {
	var f Fan
	got := f.offsetRadians()
	want := float32(math.Pi / 4)
	if got != want {
		t.Errorf("expected default offset %v, got %v", want, got)
	}
}

func TestFanOffsetRadiansCustom(t *testing.T) {
	f := Fan{OffsetRadians: math.Pi / 3}
	want := float32(math.Pi / 3)
	if got := f.offsetRadians(); got != want {
		t.Errorf("expected custom offset %v, got %v", want, got)
	}
}

func TestFanLayoutEmpty(t *testing.T) {
	var f Fan
	gtx := newFanGtx()
	dims := f.Layout(gtx)
	// Layout returns gtx.Constraints.Max regardless.
	if dims.Size != gtx.Constraints.Max {
		t.Errorf("expected dims to equal constraint max %v, got %v", gtx.Constraints.Max, dims.Size)
	}
}

func TestFanLayoutSingleItem(t *testing.T) {
	var f Fan
	gtx := newFanGtx()
	called := false
	dims := f.Layout(gtx, Item(false, func(gtx layout.Context) layout.Dimensions {
		called = true
		return layout.Dimensions{Size: image.Pt(40, 20)}
	}))
	if !called {
		t.Errorf("expected item widget to be invoked")
	}
	if dims.Size != gtx.Constraints.Max {
		t.Errorf("expected dims to equal constraints max, got %v", dims.Size)
	}
}

func TestFanLayoutMultipleItems(t *testing.T) {
	var f Fan
	gtx := newFanGtx()
	calls := 0
	items := []FanItem{
		Item(false, func(gtx layout.Context) layout.Dimensions {
			calls++
			return layout.Dimensions{Size: image.Pt(20, 20)}
		}),
		Item(true, func(gtx layout.Context) layout.Dimensions {
			calls++
			return layout.Dimensions{Size: image.Pt(30, 20)}
		}),
		Item(false, func(gtx layout.Context) layout.Dimensions {
			calls++
			return layout.Dimensions{Size: image.Pt(40, 20)}
		}),
	}
	f.Layout(gtx, items...)
	if calls != 3 {
		t.Errorf("expected 3 widget calls, got %d", calls)
	}
	if len(f.itemsCache) != 3 {
		t.Errorf("expected itemsCache len 3, got %d", len(f.itemsCache))
	}
}

func TestFanLayoutWithHollowRadius(t *testing.T) {
	// Specifying HollowRadius should drive radius from gtx.Dp(*HollowRadius)
	// rather than the default heuristic. Successful layout (no panic) plus
	// a populated cache is sufficient verification.
	hr := unit.Dp(50)
	f := Fan{HollowRadius: &hr}
	gtx := newFanGtx()
	dims := f.Layout(gtx,
		Item(false, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(20, 20)}
		}),
		Item(false, func(gtx layout.Context) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(20, 20)}
		}),
	)
	if dims.Size != gtx.Constraints.Max {
		t.Errorf("expected dims to equal constraints max, got %v", dims.Size)
	}
}

func TestFanLayoutCachesAcrossCalls(t *testing.T) {
	// The Fan is supposed to reuse its itemsCache across invocations
	// (cache slice is reset to length 0 but capacity is reused).
	var f Fan
	gtx := newFanGtx()
	for range 3 {
		f.Layout(gtx,
			Item(false, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(20, 20)}
			}),
			Item(false, func(gtx layout.Context) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(25, 20)}
			}),
		)
	}
	if len(f.itemsCache) != 2 {
		t.Errorf("expected itemsCache len 2 after re-layout, got %d", len(f.itemsCache))
	}
}

func TestFanFanParamsString(t *testing.T) {
	// Smoke test that String() doesn't crash and returns a non-empty value.
	p := fanParams{arc: 1.5, radius: 100, len: 4}
	s := p.String()
	if s == "" {
		t.Errorf("expected non-empty fanParams string")
	}
}
