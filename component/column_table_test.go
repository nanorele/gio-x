package component

import (
	"image"
	"image/color"
	"testing"

	"github.com/nanorele/gio/f32"
	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/pointer"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/text"
	"github.com/nanorele/gio/unit"
	"github.com/nanorele/gio/widget/material"
)

func tblDragPress(x, y float32) pointer.Event {
	return pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: f32.Pt(x, y), Buttons: pointer.ButtonPrimary}
}

func tblDrag(x, y float32) pointer.Event {
	return pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(x, y), Buttons: pointer.ButtonPrimary}
}

func tblDragRelease(x, y float32) pointer.Event {
	return pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(x, y), Buttons: pointer.ButtonPrimary}
}

func columnTableGtx(r *input.Router, w int) layout.Context {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(w, 400)),
	}
	if r != nil {
		gtx.Source = r.Source()
	}
	return gtx
}

func columnTableSampleCols() []TableColumn {
	return []TableColumn{
		{Title: "A", Width: unit.Dp(50), Min: unit.Dp(20), Align: text.Start},
		{Title: "B", Width: 0, Align: text.Start},
		{Title: "C", Width: unit.Dp(60), Align: text.End},
	}
}

func columnTableColors() TableColors {
	return TableColors{
		HeaderBg:     color.NRGBA{R: 24, G: 24, B: 24, A: 255},
		HeaderFg:     color.NRGBA{R: 150, G: 150, B: 150, A: 255},
		Separator:    color.NRGBA{R: 60, G: 60, B: 60, A: 255},
		ResizeHandle: color.NRGBA{R: 14, G: 99, B: 156, A: 255},
	}
}

func TestNewColumnTable_DetectsFlexColumn(t *testing.T) {
	tbl := NewColumnTable(columnTableSampleCols())
	if tbl.flexIdx != 1 {
		t.Errorf("flexIdx = %d, want 1 (the zero-width column)", tbl.flexIdx)
	}
}

func TestColumnTable_Resizable(t *testing.T) {
	tbl := NewColumnTable(columnTableSampleCols())
	if !tbl.resizable(0) {
		t.Error("fixed non-last column 0 must be resizable")
	}
	if tbl.resizable(1) {
		t.Error("the flexible column must not be resizable")
	}
	if !tbl.resizable(2) {
		t.Error("the last column (right of flex) must be resizable via its inner edge")
	}
}

func TestColumnTable_ResizeColClampsToMin(t *testing.T) {
	tbl := NewColumnTable(columnTableSampleCols())
	gtx := columnTableGtx(nil, 1000)
	tbl.resizeCol(gtx, 0, -1000)
	if tbl.override[0] != 20 {
		t.Errorf("override[0] = %d, want clamped to Min 20", tbl.override[0])
	}
}

func TestColumnTable_ResizeColKeepsFlexAboveMinimum(t *testing.T) {
	tbl := NewColumnTable(columnTableSampleCols())
	gtx := columnTableGtx(nil, 1000)
	tbl.resizeCol(gtx, 0, 100000)
	if tbl.override[0] != 876 {
		t.Errorf("override[0] = %d, want 876 (flex kept at its %d-dp minimum)", tbl.override[0], tableMinFlex)
	}
}

func TestColumnTable_HeaderAndRowRender(t *testing.T) {
	tbl := NewColumnTable(columnTableSampleCols())
	th := material.NewTheme()
	colors := columnTableColors()
	var r input.Router

	for i := 0; i < 2; i++ {
		gtx := columnTableGtx(&r, 800)
		hd := tbl.Header(gtx, th, colors)
		if hd.Size.X != 800 || hd.Size.Y <= 0 {
			t.Fatalf("header dims = %+v, want full width and positive height", hd.Size)
		}
		rd := tbl.Row(gtx, func(i int) layout.Widget {
			return func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(th, unit.Sp(11), tbl.cols[i].Title)
				return lbl.Layout(gtx)
			}
		})
		if rd.Size.X <= 0 {
			t.Fatalf("row dims = %+v", rd.Size)
		}
		r.Frame(gtx.Ops)
	}
}

func TestColumnTable_HandleXSideRelativeToFlex(t *testing.T) {
	tbl := NewColumnTable([]TableColumn{
		{Title: "A", Width: unit.Dp(50), Align: text.Start},
		{Title: "B", Width: 0, Align: text.Start},
		{Title: "C", Width: unit.Dp(60), Align: text.Start},
		{Title: "D", Width: unit.Dp(40), Align: text.End},
	})
	gtx := columnTableGtx(nil, 1000)
	xs := tbl.boundaries(gtx)

	if got := tbl.handleX(xs, 0); got != xs[0] {
		t.Errorf("handleX(0) = %d, want right edge xs[0]=%d", got, xs[0])
	}
	if got := tbl.handleX(xs, 2); got != xs[1] {
		t.Errorf("handleX(2) = %d, want left edge xs[1]=%d (not right edge xs[2]=%d)", got, xs[1], xs[2])
	}
}

func TestColumnTable_DragResizeChangesWidth(t *testing.T) {
	tbl := NewColumnTable(columnTableSampleCols())
	th := material.NewTheme()
	colors := columnTableColors()
	var r input.Router

	const y = 12
	var hx int
	frame := func(evs ...pointer.Event) {
		gtx := columnTableGtx(&r, 1000)
		xs := tbl.boundaries(gtx)
		hx = tbl.handleX(xs, 0)
		for _, e := range evs {
			r.Queue(e)
		}
		tbl.Header(gtx, th, colors)
		r.Frame(gtx.Ops)
	}

	frame()
	orig := tbl.fixedPx(columnTableGtx(nil, 1000), 0)

	hxf := float32(hx)
	frame(tblDragPress(hxf, y))
	frame()
	frame(tblDrag(hxf+40, y))
	frame()
	frame(tblDragRelease(hxf+40, y))
	frame()

	got := tbl.override[0]
	if got < orig+20 || got > orig+40 {
		t.Fatalf("override[0] = %d after a +40px drag, want within [%d,%d] of original %d", got, orig+20, orig+40, orig)
	}
}

func TestColumnTable_DragLastColumnInverted(t *testing.T) {
	tbl := NewColumnTable(columnTableSampleCols())
	th := material.NewTheme()
	colors := columnTableColors()
	var r input.Router

	last := len(tbl.cols) - 1
	const y = 12
	var hx int
	frame := func(evs ...pointer.Event) {
		gtx := columnTableGtx(&r, 1000)
		xs := tbl.boundaries(gtx)
		hx = tbl.handleX(xs, last)
		for _, e := range evs {
			r.Queue(e)
		}
		tbl.Header(gtx, th, colors)
		r.Frame(gtx.Ops)
	}

	frame()
	orig := tbl.fixedPx(columnTableGtx(nil, 1000), last)

	hxf := float32(hx)
	frame(tblDragPress(hxf, y))
	frame()
	frame(tblDrag(hxf+20, y))
	frame()
	frame(tblDragRelease(hxf+20, y))
	frame()

	got := tbl.override[last]
	if got >= orig {
		t.Fatalf("dragging the last column's inner handle right must SHRINK it: override[%d] = %d, original %d", last, got, orig)
	}
	if got < orig-25 || got > orig-15 {
		t.Fatalf("override[%d] = %d after a +20px right drag, want within [%d,%d] (inverted delta)", last, got, orig-25, orig-15)
	}
}

func TestColumnTable_NoFlexColumnDisablesResize(t *testing.T) {
	tbl := NewColumnTable([]TableColumn{
		{Title: "A", Width: unit.Dp(40)},
		{Title: "B", Width: unit.Dp(40)},
	})
	if tbl.flexIdx != -1 {
		t.Fatalf("flexIdx = %d, want -1 when no zero-width column", tbl.flexIdx)
	}
	if tbl.resizable(0) {
		t.Error("without a flexible absorber, no column should be resizable")
	}
}
