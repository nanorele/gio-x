package debug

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
)

// TestRGBValid verifies that rgb correctly parses valid 6- and 8-character
// hex color strings, with and without a leading '#'.
func TestRGBValid(t *testing.T) {
	cases := []struct {
		in   string
		want color.NRGBA
	}{
		{"#000000", color.NRGBA{R: 0, G: 0, B: 0, A: 255}},
		{"#ffffff", color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
		{"#abcdef", color.NRGBA{R: 0xab, G: 0xcd, B: 0xef, A: 255}},
		{"abcdef", color.NRGBA{R: 0xab, G: 0xcd, B: 0xef, A: 255}},
		{"#11223344", color.NRGBA{R: 0x11, G: 0x22, B: 0x33, A: 0x44}},
		{"#c077f9", color.NRGBA{R: 0xc0, G: 0x77, B: 0xf9, A: 255}},
		// Mixed case should still parse.
		{"#AaBbCc", color.NRGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 255}},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got := rgb(tc.in)
			if got != tc.want {
				t.Errorf("rgb(%q) = %+v, want %+v", tc.in, got, tc.want)
			}
		})
	}
}

// TestRGBPanicsOnInvalid verifies that rgb panics for malformed inputs.
// The contract says malformed strings (odd length, >8 chars, non-hex digits)
// must not silently succeed.
func TestRGBPanicsOnInvalid(t *testing.T) {
	cases := []string{
		"#abc",         // odd length after trim
		"#abcde",       // odd length
		"#abcdefabc",   // > 8 chars
		"#zzzzzz",      // non-hex
		"#gghhii",      // non-hex
	}
	for _, in := range cases {
		t.Run(in, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Errorf("rgb(%q) did not panic on invalid input", in)
				}
			}()
			_ = rgb(in)
		})
	}
}

// TestDragBoxResetClearsCommitted verifies that Reset zeroes out any
// accumulated drag distance.
func TestDragBoxResetClearsCommitted(t *testing.T) {
	var d dragBox
	d.committedDrag = image.Pt(50, 100)
	d.activeDrag = image.Pt(7, 8)
	if got, want := d.CurrentDrag(), image.Pt(57, 108); got != want {
		t.Fatalf("CurrentDrag() = %v, want %v", got, want)
	}
	d.Reset()
	if d.committedDrag != (image.Point{}) {
		t.Errorf("Reset did not clear committedDrag, got %v", d.committedDrag)
	}
	// activeDrag is intentionally not cleared by Reset; CurrentDrag should now
	// equal whatever activeDrag was.
	if got, want := d.CurrentDrag(), image.Pt(7, 8); got != want {
		t.Errorf("after Reset, CurrentDrag() = %v, want %v", got, want)
	}
}

// TestDragBoxCurrentDragSums verifies that CurrentDrag is the sum of the
// committed and in-progress drag values.
func TestDragBoxCurrentDragSums(t *testing.T) {
	cases := []struct {
		committed image.Point
		active    image.Point
		want      image.Point
	}{
		{image.Point{}, image.Point{}, image.Point{}},
		{image.Pt(1, 2), image.Pt(3, 4), image.Pt(4, 6)},
		{image.Pt(-5, 10), image.Pt(5, -10), image.Pt(0, 0)},
	}
	for _, tc := range cases {
		var d dragBox
		d.committedDrag = tc.committed
		d.activeDrag = tc.active
		if got := d.CurrentDrag(); got != tc.want {
			t.Errorf("committed=%v active=%v CurrentDrag()=%v, want %v",
				tc.committed, tc.active, got, tc.want)
		}
	}
}

// TestDragBoxActiveByHover ensures Active reflects the hovering field
// without requiring a full Update cycle.
func TestDragBoxActiveByHover(t *testing.T) {
	var d dragBox
	if d.Active() {
		t.Errorf("expected fresh dragBox to be inactive")
	}
	d.hovering = true
	if !d.Active() {
		t.Errorf("expected dragBox with hovering=true to be active")
	}
}

// TestConstraintEditorInitDefaults verifies that init populates zero-value
// fields with the package defaults.
func TestConstraintEditorInitDefaults(t *testing.T) {
	var c ConstraintEditor
	c.init()
	if c.LineWidth != 1 {
		t.Errorf("LineWidth = %v, want 1", c.LineWidth)
	}
	if c.MinSize != 5 {
		t.Errorf("MinSize = %v, want 5", c.MinSize)
	}
	if c.TextSize != 12 {
		t.Errorf("TextSize = %v, want 12", c.TextSize)
	}
	zero := color.NRGBA{}
	if c.MinColor == zero {
		t.Errorf("MinColor was not initialized to a non-zero default")
	}
	if c.MaxColor == zero {
		t.Errorf("MaxColor was not initialized to a non-zero default")
	}
	if c.SizeColor == zero {
		t.Errorf("SizeColor was not initialized to a non-zero default")
	}
	// SurfaceColor's default is intentionally near-transparent: A == 0.
	// We only assert that init does not crash and leaves a deterministic value.
	if c.SurfaceColor.A != 0 {
		t.Errorf("SurfaceColor default alpha = %d, want 0", c.SurfaceColor.A)
	}
}

// TestConstraintEditorInitPreservesExplicit verifies that init does NOT
// overwrite values the caller has already populated.
func TestConstraintEditorInitPreservesExplicit(t *testing.T) {
	custom := color.NRGBA{R: 1, G: 2, B: 3, A: 4}
	c := ConstraintEditor{
		LineWidth:    7,
		MinSize:      8,
		TextSize:     9,
		MinColor:     custom,
		MaxColor:     custom,
		SizeColor:    custom,
		SurfaceColor: custom,
	}
	c.init()
	if c.LineWidth != 7 {
		t.Errorf("LineWidth was overwritten: got %v", c.LineWidth)
	}
	if c.MinSize != 8 {
		t.Errorf("MinSize was overwritten: got %v", c.MinSize)
	}
	if c.TextSize != 9 {
		t.Errorf("TextSize was overwritten: got %v", c.TextSize)
	}
	if c.MinColor != custom || c.MaxColor != custom || c.SizeColor != custom || c.SurfaceColor != custom {
		t.Errorf("color fields were overwritten by init")
	}
}

// TestGetTagCachesByIdentity verifies that getTag returns the same
// *ConstraintEditor for the same tag and a different one for a new tag.
func TestGetTagCachesByIdentity(t *testing.T) {
	tagA := struct{ name string }{"a"}
	tagB := struct{ name string }{"b"}

	a1 := getTag(tagA)
	a2 := getTag(tagA)
	b1 := getTag(tagB)

	if a1 == nil || a2 == nil || b1 == nil {
		t.Fatalf("getTag returned nil")
	}
	if a1 != a2 {
		t.Errorf("expected getTag to return the same pointer for the same tag")
	}
	if a1 == b1 {
		t.Errorf("expected getTag to return different pointers for different tags")
	}
}

// TestSetActiveEditor exercises the package-level active-editor accessors.
// The active editor begins nil and should be settable and clearable.
func TestSetActiveEditor(t *testing.T) {
	prev := getActiveEditor()
	t.Cleanup(func() { setActiveEditor(prev) })

	editor := &ConstraintEditor{}
	setActiveEditor(editor)
	if got := getActiveEditor(); got != editor {
		t.Errorf("getActiveEditor() = %p, want %p", got, editor)
	}
	setActiveEditor(nil)
	if got := getActiveEditor(); got != nil {
		t.Errorf("getActiveEditor() = %p, want nil", got)
	}
}

// TestOutlineDoesNotPanic verifies that outline produces a path spec for
// representative width/area combinations without crashing.
func TestOutlineDoesNotPanic(t *testing.T) {
	cases := []struct {
		width int
		area  image.Point
	}{
		{1, image.Pt(100, 100)},
		{1, image.Pt(2, 2)},     // area only just larger than width
		{1, image.Pt(1, 1)},     // area not larger than width: skip inner
		{1, image.Pt(0, 0)},     // empty area
		{5, image.Pt(50, 5)},    // narrow strip
	}
	for _, tc := range cases {
		var ops op.Ops
		// Must not panic.
		_ = outline(&ops, tc.width, tc.area)
	}
}

// TestPackageLayoutSmokeTest verifies that the package-level Layout and
// Wrap helpers route through getTag and invoke the wrapped widget exactly
// once per call. It also verifies that distinct tags produce independent
// state objects.
func TestPackageLayoutSmokeTest(t *testing.T) {
	gtx := newTestContext(image.Pt(200, 200))
	called := 0
	wrapped := func(gtx layout.Context) layout.Dimensions {
		called++
		return layout.Dimensions{Size: image.Pt(50, 50)}
	}

	tag := struct{ name string }{"smoke-tag"}

	// Direct Layout call.
	dims := Layout(gtx, tag, wrapped)
	if called != 1 {
		t.Errorf("expected wrapped widget to be called once, got %d", called)
	}
	if dims.Size != image.Pt(50, 50) {
		t.Errorf("Layout() returned size %v, want %v", dims.Size, image.Pt(50, 50))
	}

	// Wrap should return a function that, when invoked, also runs the widget.
	w := Wrap(tag, wrapped)
	dims = w(newTestContext(image.Pt(200, 200)))
	if called != 2 {
		t.Errorf("expected wrapped widget to be called twice after Wrap+invoke, got %d", called)
	}
	if dims.Size != image.Pt(50, 50) {
		t.Errorf("Wrap()(gtx) returned size %v, want %v", dims.Size, image.Pt(50, 50))
	}

	// Repeating Wrap with the same tag must reuse the cached state.
	if got, want := getTag(tag), getTag(tag); got != want {
		t.Errorf("getTag should be stable for same tag")
	}
}

// TestConstraintEditorLayoutNoFocusNoPanic exercises the unfocused branch of
// ConstraintEditor.Layout end-to-end against a fresh input source. Without
// focus, the editor should simply return the wrapped widget's dimensions.
func TestConstraintEditorLayoutNoFocusNoPanic(t *testing.T) {
	gtx := newTestContext(image.Pt(300, 300))
	c := &ConstraintEditor{}
	wantSize := image.Pt(40, 60)
	dims := c.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: wantSize}
	})
	if dims.Size != wantSize {
		t.Errorf("ConstraintEditor.Layout returned size %v, want %v", dims.Size, wantSize)
	}
	// init() should have populated the defaults via Layout.
	if c.LineWidth == 0 || c.MinSize == 0 || c.TextSize == 0 {
		t.Errorf("Layout did not initialize defaults: LineWidth=%v MinSize=%v TextSize=%v",
			c.LineWidth, c.MinSize, c.TextSize)
	}
}

func newTestContext(size image.Point) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         &ops,
	}
}
