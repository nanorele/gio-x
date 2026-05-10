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
	"github.com/nanorele/gio/widget"
	"github.com/nanorele/gio/widget/material"

	materials "github.com/nanorele/gio-x/component"
)

func newMenuGtx(min, max image.Point) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Constraints{Min: min, Max: max},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Unix(0, 0),
		Locale:      system.Locale{},
		Ops:         &ops,
	}
}

func TestSurfaceConstructor(t *testing.T) {
	th := newThemeForTest()
	s := materials.Surface(th)
	if s.Theme != th {
		t.Errorf("expected Surface.Theme to be supplied theme")
	}
	if s.ShadowStyle.CornerRadius != unit.Dp(4) {
		t.Errorf("expected default CornerRadius=4dp, got %v", s.ShadowStyle.CornerRadius)
	}
	if s.ShadowStyle.Elevation != unit.Dp(4) {
		t.Errorf("expected default Elevation=4dp, got %v", s.ShadowStyle.Elevation)
	}
}

func TestSurfaceLayoutUsesThemeBgWhenFillEmpty(t *testing.T) {
	th := newThemeForTest()
	s := materials.Surface(th)
	// Fill is left empty; should fall back to theme.Bg.
	gtx := newMenuGtx(image.Pt(50, 50), image.Pt(200, 200))
	dims := s.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(20, 20)}
	})
	if dims.Size.X == 0 || dims.Size.Y == 0 {
		t.Errorf("expected non-zero surface dims, got %v", dims.Size)
	}
}

func TestSurfaceLayoutWithExplicitFill(t *testing.T) {
	th := newThemeForTest()
	s := materials.Surface(th)
	s.Fill = color.NRGBA{R: 0xAA, G: 0xBB, B: 0xCC, A: 0xFF}
	gtx := newMenuGtx(image.Pt(50, 50), image.Pt(200, 200))
	// Should not panic with explicit fill.
	_ = s.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(20, 20)}
	})
}

func TestDividerConstructorDefaults(t *testing.T) {
	th := newThemeForTest()
	d := materials.Divider(th)
	if d.Thickness != unit.Dp(1) {
		t.Errorf("expected Thickness=1dp, got %v", d.Thickness)
	}
	if d.Inset.Top != unit.Dp(8) || d.Inset.Bottom != unit.Dp(8) {
		t.Errorf("expected default top/bottom inset 8dp, got top=%v bot=%v", d.Inset.Top, d.Inset.Bottom)
	}
	// Subheading should be empty for plain Divider.
	empty := material.LabelStyle{}
	if d.Subheading != empty {
		t.Errorf("expected empty subheading for plain Divider")
	}
}

func TestSubheadingDividerHasSubheading(t *testing.T) {
	th := newThemeForTest()
	d := materials.SubheadingDivider(th, "Section")
	empty := material.LabelStyle{}
	if d.Subheading == empty {
		t.Errorf("expected non-empty subheading")
	}
	if d.Subheading.Text != "Section" {
		t.Errorf("expected subheading text 'Section', got %q", d.Subheading.Text)
	}
}

func TestDividerLayoutZeroMinX(t *testing.T) {
	th := newThemeForTest()
	d := materials.Divider(th)
	// Min.X = 0 is documented to render nothing.
	gtx := newMenuGtx(image.Pt(0, 0), image.Pt(100, 100))
	dims := d.Layout(gtx)
	if dims != (layout.Dimensions{}) {
		t.Errorf("expected zero dims when Min.X=0, got %v", dims)
	}
}

func TestDividerLayoutNonZero(t *testing.T) {
	th := newThemeForTest()
	d := materials.Divider(th)
	gtx := newMenuGtx(image.Pt(100, 0), image.Pt(100, 100))
	dims := d.Layout(gtx)
	if dims.Size.X == 0 {
		t.Errorf("expected non-zero width, got %v", dims.Size)
	}
}

func TestSubheadingDividerLayoutNonZero(t *testing.T) {
	th := newThemeForTest()
	d := materials.SubheadingDivider(th, "Hello")
	gtx := newMenuGtx(image.Pt(100, 0), image.Pt(200, 200))
	dims := d.Layout(gtx)
	if dims.Size.X == 0 {
		t.Errorf("expected non-zero width, got %v", dims.Size)
	}
}

func TestMenuItemConstructor(t *testing.T) {
	th := newThemeForTest()
	var clk widget.Clickable
	mi := materials.MenuItem(th, &clk, "Open File")
	if mi.State != &clk {
		t.Errorf("expected State to be supplied Clickable")
	}
	if mi.Label.Text != "Open File" {
		t.Errorf("expected label text 'Open File', got %q", mi.Label.Text)
	}
	if mi.IconSize != unit.Dp(24) {
		t.Errorf("expected IconSize=24dp, got %v", mi.IconSize)
	}
}

func TestMenuItemLayoutCompact(t *testing.T) {
	th := newThemeForTest()
	var clk widget.Clickable
	mi := materials.MenuItem(th, &clk, "Compact Item")
	// Min.X=0 → compact mode.
	gtx := newMenuGtx(image.Pt(0, 0), image.Pt(500, 500))
	dims := mi.Layout(gtx)
	if dims.Size.X == 0 || dims.Size.Y == 0 {
		t.Errorf("expected non-zero dims in compact mode, got %v", dims.Size)
	}
}

func TestMenuItemLayoutWithMinWidth(t *testing.T) {
	th := newThemeForTest()
	var clk widget.Clickable
	mi := materials.MenuItem(th, &clk, "Item")
	gtx := newMenuGtx(image.Pt(200, 0), image.Pt(500, 500))
	dims := mi.Layout(gtx)
	// With Min.X=200, the resulting width should be at least 200.
	if dims.Size.X < 200 {
		t.Errorf("expected width >= 200 with Min.X=200, got %d", dims.Size.X)
	}
}

func TestMenuHintText(t *testing.T) {
	th := newThemeForTest()
	hint := materials.MenuHintText(th, "Ctrl+O")
	if hint.Text != "Ctrl+O" {
		t.Errorf("expected text 'Ctrl+O', got %q", hint.Text)
	}
	if hint.Color.A != 0xaa {
		t.Errorf("expected MenuHintText alpha=0xaa, got %x", hint.Color.A)
	}
}

func TestDividerSubheadingText(t *testing.T) {
	th := newThemeForTest()
	sub := materials.DividerSubheadingText(th, "Heading")
	if sub.Text != "Heading" {
		t.Errorf("expected text 'Heading', got %q", sub.Text)
	}
	if sub.Color.A != 0xaa {
		t.Errorf("expected DividerSubheadingText alpha=0xaa, got %x", sub.Color.A)
	}
}

func TestMenuConstructor(t *testing.T) {
	th := newThemeForTest()
	var state materials.MenuState
	m := materials.Menu(th, &state)
	if m.MenuState != &state {
		t.Errorf("expected MenuState to be supplied state")
	}
	if m.OptionList.Axis != layout.Vertical {
		t.Errorf("expected vertical axis, got %v", m.OptionList.Axis)
	}
	if m.Inset.Top != unit.Dp(8) || m.Inset.Bottom != unit.Dp(8) {
		t.Errorf("expected vertical insets 8dp")
	}
}

func TestMenuLayoutEmptyOptions(t *testing.T) {
	th := newThemeForTest()
	var state materials.MenuState
	m := materials.Menu(th, &state)
	gtx := newMenuGtx(image.Pt(50, 50), image.Pt(200, 200))
	// Should not panic with no options.
	_ = m.Layout(gtx)
}

func TestMenuLayoutWithOptions(t *testing.T) {
	th := newThemeForTest()
	var state materials.MenuState
	var clk widget.Clickable
	state.Options = []func(gtx layout.Context) layout.Dimensions{
		func(gtx layout.Context) layout.Dimensions {
			return materials.MenuItem(th, &clk, "First").Layout(gtx)
		},
		func(gtx layout.Context) layout.Dimensions {
			return materials.MenuItem(th, &clk, "Second").Layout(gtx)
		},
	}
	m := materials.Menu(th, &state)
	gtx := newMenuGtx(image.Pt(50, 50), image.Pt(400, 400))
	dims := m.Layout(gtx)
	if dims.Size.X == 0 || dims.Size.Y == 0 {
		t.Errorf("expected non-zero menu dims, got %v", dims.Size)
	}
}
