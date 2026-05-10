package component_test

import (
	"image"
	"testing"
	"time"

	"github.com/nanorele/gio-x/outlay"
	"github.com/nanorele/gio/io/input"
	"github.com/nanorele/gio/io/system"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/unit"
	"github.com/nanorele/gio/widget/material"

	materials "github.com/nanorele/gio-x/component"
)

func newGridGtx(size image.Point) layout.Context {
	var ops op.Ops
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Unix(0, 0),
		Locale:      system.Locale{},
		Ops:         &ops,
	}
}

func TestGridConstructor(t *testing.T) {
	th := newThemeForTest()
	var state materials.GridState
	g := materials.Grid(th, &state)
	if g.State != &state {
		t.Errorf("expected Grid.State to be supplied state pointer")
	}
}

func TestTableConstructor(t *testing.T) {
	th := newThemeForTest()
	var state materials.GridState
	tbl := materials.Table(th, &state)
	if tbl.State != &state {
		t.Errorf("expected Table.State to be supplied state pointer")
	}
}

func TestGridLayoutBasic(t *testing.T) {
	th := newThemeForTest()
	var state materials.GridState
	g := materials.Grid(th, &state)

	gtx := newGridGtx(image.Pt(200, 200))

	rowsLaidOut := 0
	dimensioner := func(axis layout.Axis, index, constraint int) int {
		return 20
	}
	cell := func(gtx layout.Context, row, col int) layout.Dimensions {
		rowsLaidOut++
		return layout.Dimensions{Size: image.Pt(20, 20)}
	}

	dims := g.Layout(gtx, 5, 5, dimensioner, cell)
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Errorf("expected non-zero dims, got %v", dims.Size)
	}
	if rowsLaidOut == 0 {
		t.Errorf("expected at least one cell to be laid out")
	}
}

func TestTableLayoutCallsHeading(t *testing.T) {
	th := newThemeForTest()
	var state materials.GridState
	tbl := materials.Table(th, &state)

	gtx := newGridGtx(image.Pt(200, 200))

	headingCalls := 0
	cellCalls := 0
	dimensioner := func(axis layout.Axis, index, constraint int) int {
		return 20
	}
	heading := func(gtx layout.Context, col int) layout.Dimensions {
		headingCalls++
		return layout.Dimensions{Size: image.Pt(20, 20)}
	}
	cell := func(gtx layout.Context, row, col int) layout.Dimensions {
		cellCalls++
		// Verify rows are 1-indexed (heading has been removed by Table.Layout).
		if row < 0 {
			t.Errorf("unexpected negative row: %d", row)
		}
		return layout.Dimensions{Size: image.Pt(20, 20)}
	}

	tbl.Layout(gtx, 3, 3, dimensioner, heading, cell)

	if headingCalls == 0 {
		t.Errorf("expected heading function to be called at least once")
	}
	if cellCalls == 0 {
		t.Errorf("expected cell function to be called at least once")
	}
	// Table forces LockedRows=1 so the header stays visible while scrolling.
	if state.Grid.LockedRows != 1 {
		t.Errorf("expected LockedRows=1 after Table.Layout, got %d", state.Grid.LockedRows)
	}
}

func TestGridLayoutWithOccupyAnchor(t *testing.T) {
	th := newThemeForTest()
	var state materials.GridState
	g := materials.Grid(th, &state)
	g.AnchorStrategy = material.Occupy

	gtx := newGridGtx(image.Pt(200, 200))
	dimensioner := func(axis layout.Axis, index, constraint int) int { return 20 }
	cell := func(gtx layout.Context, row, col int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(20, 20)}
	}
	// Should not panic with Occupy strategy.
	g.Layout(gtx, 3, 3, dimensioner, cell)
}

func TestGridLayoutWithOverlayAnchor(t *testing.T) {
	th := newThemeForTest()
	var state materials.GridState
	g := materials.Grid(th, &state)
	g.AnchorStrategy = material.Overlay

	gtx := newGridGtx(image.Pt(200, 200))
	dimensioner := func(axis layout.Axis, index, constraint int) int { return 20 }
	cell := func(gtx layout.Context, row, col int) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(20, 20)}
	}
	// Should not panic with Overlay strategy.
	g.Layout(gtx, 3, 3, dimensioner, cell)
}

func TestGridStateExposesEmbeddedFields(t *testing.T) {
	// Sanity check: GridState embeds outlay.Grid and two scrollbars.
	var state materials.GridState
	// Set fields to ensure they're accessible via the embedded type.
	state.Grid.LockedRows = 2
	if state.Grid.LockedRows != 2 {
		t.Errorf("expected access to embedded outlay.Grid.LockedRows")
	}
}

// Confirm that Table is type-compatible with GridStyle conversion.
// (Internally, TableStyle is `type TableStyle GridStyle`.)
func TestTableStyleIsCompatible(t *testing.T) {
	th := newThemeForTest()
	var state materials.GridState
	tbl := materials.Table(th, &state)
	// Convert TableStyle -> GridStyle and back; they should round-trip.
	var gs materials.GridStyle = materials.GridStyle(tbl)
	if gs.State != tbl.State {
		t.Errorf("expected conversion to preserve State pointer")
	}
}

// Make sure outlay package types are reachable through the constructors,
// and that AxisPosition is part of the embedded Grid.
func TestGridStateAxisPosition(t *testing.T) {
	var state materials.GridState
	state.Grid.Vertical = outlay.AxisPosition{Length: 100, OffsetAbs: 25}
	if state.Grid.Vertical.OffsetAbs != 25 {
		t.Errorf("expected OffsetAbs=25, got %d", state.Grid.Vertical.OffsetAbs)
	}
}
