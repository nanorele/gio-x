// SPDX-License-Identifier: Unlicense OR MIT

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
	"github.com/nanorele/gio/unit"
	"github.com/nanorele/gio/widget"
	"github.com/nanorele/gio/widget/material"

	"golang.org/x/exp/shiny/materialdesign/icons"
)

func menuGtx(r *input.Router, w, h int) layout.Context {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(w, h)),
	}
	if r != nil {
		gtx.Source = r.Source()
	}
	return gtx
}

func menuColors() MenuColors {
	return MenuColors{
		Surface:  color.NRGBA{R: 10, A: 255},
		Border:   color.NRGBA{R: 20, A: 255},
		Hover:    color.NRGBA{R: 30, A: 255},
		Divider:  color.NRGBA{R: 40, A: 255},
		Fg:       color.NRGBA{R: 50, A: 255},
		Muted:    color.NRGBA{R: 60, A: 255},
		Disabled: color.NRGBA{R: 70, A: 255},
		Danger:   color.NRGBA{R: 80, A: 255},
	}
}

func testMenu() AnchoredMenu {
	th := material.NewTheme()
	th.Shaper = ctShaper()
	return AnchoredMenu{Theme: th, Colors: menuColors(), MinWidthDp: MenuMinWidthDp}
}

func mPress(p f32.Point) pointer.Event {
	return pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Position: p, Buttons: pointer.ButtonPrimary}
}

func mRelease(p f32.Point) pointer.Event {
	return pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: p, Buttons: pointer.ButtonPrimary}
}

func mMove(p f32.Point) pointer.Event {
	return pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: p}
}

func TestMenuAnchorResolve(t *testing.T) {
	clamp := image.Pt(800, 600)
	cases := []struct {
		name   string
		anchor MenuAnchor
		size   image.Point
		want   image.Point
	}{
		{"plain", MenuAnchor{Pt: image.Pt(10, 10)}, image.Pt(100, 100), image.Pt(10, 10)},
		{"align-right", MenuAnchor{Pt: image.Pt(300, 40), AlignRight: true}, image.Pt(120, 80), image.Pt(180, 40)},
		{"align-bottom", MenuAnchor{Pt: image.Pt(10, 300), AlignBottom: true}, image.Pt(120, 80), image.Pt(10, 220)},
		{"align-both", MenuAnchor{Pt: image.Pt(300, 300), AlignRight: true, AlignBottom: true}, image.Pt(120, 80), image.Pt(180, 220)},
		{"clamp-overflow-right", MenuAnchor{Pt: image.Pt(750, 10), Clamp: clamp}, image.Pt(100, 100), image.Pt(700, 10)},
		{"clamp-overflow-bottom", MenuAnchor{Pt: image.Pt(10, 550), Clamp: clamp}, image.Pt(100, 100), image.Pt(10, 500)},
		{"clamp-underflow-x", MenuAnchor{Pt: image.Pt(-20, 10), Clamp: clamp}, image.Pt(100, 100), image.Pt(0, 10)},
		{"clamp-underflow-y", MenuAnchor{Pt: image.Pt(10, -20), Clamp: clamp}, image.Pt(100, 100), image.Pt(10, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.anchor.Resolve(c.size); got != c.want {
				t.Errorf("Resolve(%v) = %v, want %v", c.size, got, c.want)
			}
			if got := c.anchor.resolve(c.size); got != c.want {
				t.Errorf("resolve(%v) = %v, want %v", c.size, got, c.want)
			}
		})
	}
}

func TestMenuRowClickFires(t *testing.T) {
	m := testMenu()
	var click widget.Clickable
	entry := MenuEntry{Label: "Item", Click: &click}
	var r input.Router
	center := f32.Pt(110, 20)

	fired := false
	step := func(evs ...pointer.Event) {
		gtx := menuGtx(&r, 220, 40)
		for _, e := range evs {
			r.Queue(e)
		}
		if entry.Click.Clicked(gtx) {
			fired = true
		}
		m.Row(gtx, entry)
		r.Frame(gtx.Ops)
	}

	step()
	step(mPress(center))
	step()
	step(mRelease(center))
	step()
	step()

	if !fired {
		t.Fatal("expected menu row click to fire after press+release at row center")
	}
}

func TestMenuRowDisabledNoClick(t *testing.T) {
	m := testMenu()
	var click widget.Clickable
	entry := MenuEntry{Label: "Item", Click: &click, Disabled: true}
	var r input.Router
	center := f32.Pt(110, 20)

	fired := false
	step := func(evs ...pointer.Event) {
		gtx := menuGtx(&r, 220, 40)
		for _, e := range evs {
			r.Queue(e)
		}
		if entry.Click.Clicked(gtx) {
			fired = true
		}
		m.Row(gtx, entry)
		r.Frame(gtx.Ops)
	}

	step()
	step(mPress(center))
	step()
	step(mRelease(center))
	step()
	step()

	if fired {
		t.Fatal("disabled menu row must not fire a click (it bypasses material.Clickable)")
	}
}

func TestMenuRowHover(t *testing.T) {
	m := testMenu()
	var click widget.Clickable
	entry := MenuEntry{Label: "Item", Click: &click}
	var r input.Router
	center := f32.Pt(110, 20)

	step := func(evs ...pointer.Event) {
		gtx := menuGtx(&r, 220, 40)
		for _, e := range evs {
			r.Queue(e)
		}
		m.Row(gtx, entry)
		r.Frame(gtx.Ops)
	}

	step()
	if entry.Click.Hovered() {
		t.Fatal("row should not be hovered before any pointer move")
	}
	step(mMove(center))
	step()
	if !entry.Click.Hovered() {
		t.Fatal("row should be hovered after a move to its center")
	}
}

func TestMenuListAllStates(t *testing.T) {
	m := testMenu()
	ic, err := widget.NewIcon(icons.ContentAdd)
	if err != nil {
		t.Fatalf("NewIcon: %v", err)
	}
	check, err := widget.NewIcon(icons.NavigationCheck)
	if err != nil {
		t.Fatalf("NewIcon: %v", err)
	}
	m.CheckIcon = check
	m.MonoFace = "monospace"

	entries := []MenuEntry{
		{Label: "Plain", Click: new(widget.Clickable)},
		{Label: "With icon", Icon: ic, Click: new(widget.Clickable)},
		{Label: "Checked", Checked: true, Click: new(widget.Clickable)},
		{Label: "Shortcut", Shortcut: "Ctrl+C", Click: new(widget.Clickable)},
		{Label: "Danger", Danger: true, Click: new(widget.Clickable)},
		{Label: "Disabled", Disabled: true, Click: new(widget.Clickable)},
		{Label: "Bold", Bold: true, Click: new(widget.Clickable)},
		{Label: "Mono path/to/file", Mono: true, Click: new(widget.Clickable)},
		{Label: "Colored", LabelCol: color.NRGBA{R: 90, G: 200, B: 250, A: 255}, Click: new(widget.Clickable)},
		{Separator: true},
	}

	gtx := menuGtx(nil, 400, 600)
	dims := m.List(gtx, nil, entries)
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("List dims = %v, want positive in both axes", dims.Size)
	}

	small := menuGtx(nil, 60, 600)
	if d := m.List(small, nil, entries); d.Size.X <= 0 || d.Size.Y <= 0 {
		t.Fatalf("truncated List dims = %v, want positive in both axes", d.Size)
	}
}

func TestMenuSurfacePressSwallow(t *testing.T) {
	m := testMenu()
	var r input.Router
	tag := new(int)
	content := func(gtx layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(100, 60)}
	}
	for i := 0; i < 2; i++ {
		gtx := menuGtx(&r, 220, 200)
		r.Queue(mPress(f32.Pt(50, 25)))
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					t.Fatalf("Surface panicked: %v", rec)
				}
			}()
			m.Surface(gtx, tag, content)
		}()
		r.Frame(gtx.Ops)
	}
}

func TestMenuDeferAtNoPanic(t *testing.T) {
	m := testMenu()
	entries := []MenuEntry{
		{Label: "One", Click: new(widget.Clickable)},
		{Separator: true},
		{Label: "Two", Danger: true, Click: new(widget.Clickable)},
	}
	gtx := menuGtx(nil, 400, 400)
	var dims layout.Dimensions
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				t.Fatalf("DeferAt panicked: %v", rec)
			}
		}()
		dims = m.DeferAt(gtx, nil, MenuAnchor{Pt: image.Pt(10, 10), Clamp: image.Pt(300, 300)}, entries)
	}()
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("DeferAt dims = %v, want positive in both axes", dims.Size)
	}
}
