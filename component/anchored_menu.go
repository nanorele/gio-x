// SPDX-License-Identifier: Unlicense OR MIT

package component

import (
	"image"
	"image/color"

	"github.com/nanorele/gio/font"
	"github.com/nanorele/gio/io/event"
	"github.com/nanorele/gio/io/pointer"
	"github.com/nanorele/gio/layout"
	"github.com/nanorele/gio/op"
	"github.com/nanorele/gio/op/clip"
	"github.com/nanorele/gio/op/paint"
	"github.com/nanorele/gio/unit"
	"github.com/nanorele/gio/widget"
	"github.com/nanorele/gio/widget/material"
)

const (
	MenuRadiusDp    = 5
	MenuRowRadiusDp = 4
	MenuBorderDp    = 1
	MenuListPadDp   = 4
	MenuRowPadVDp   = 5
	MenuRowPadHDp   = 10
	MenuGutterDp    = 18
	MenuMinWidthDp  = 168
)

type MenuEntry struct {
	Label     string
	Shortcut  string
	Icon      *widget.Icon
	Click     *widget.Clickable
	Danger    bool
	Disabled  bool
	Checked   bool
	Bold      bool
	Mono      bool
	Separator bool
	LabelCol  color.NRGBA
}

type MenuColors struct {
	Surface  color.NRGBA
	Border   color.NRGBA
	Hover    color.NRGBA
	Divider  color.NRGBA
	Fg       color.NRGBA
	Muted    color.NRGBA
	Disabled color.NRGBA
	Danger   color.NRGBA
}

type MenuAnchor struct {
	Pt          image.Point
	AlignRight  bool
	AlignBottom bool
	Clamp       image.Point
}

func (a MenuAnchor) Resolve(size image.Point) image.Point {
	return a.resolve(size)
}

func (a MenuAnchor) resolve(size image.Point) image.Point {
	x, y := a.Pt.X, a.Pt.Y
	if a.AlignRight {
		x -= size.X
	}
	if a.AlignBottom {
		y -= size.Y
	}
	if a.Clamp.X > 0 {
		if x+size.X > a.Clamp.X {
			x = a.Clamp.X - size.X
		}
		if x < 0 {
			x = 0
		}
	}
	if a.Clamp.Y > 0 {
		if y+size.Y > a.Clamp.Y {
			y = a.Clamp.Y - size.Y
		}
		if y < 0 {
			y = 0
		}
	}
	return image.Pt(x, y)
}

type AnchoredMenu struct {
	Theme      *material.Theme
	Colors     MenuColors
	MonoFace   font.Typeface
	CheckIcon  *widget.Icon
	MinWidthDp int
}

func MenuShadow(gtx layout.Context, sz image.Point) {
	if sz.X <= 0 || sz.Y <= 0 {
		return
	}
	radius := gtx.Dp(unit.Dp(MenuRadiusDp))
	layers := []struct {
		spread, dy int
		a          uint8
	}{
		{gtx.Dp(2), gtx.Dp(1), 34},
		{gtx.Dp(5), gtx.Dp(2), 22},
		{gtx.Dp(9), gtx.Dp(4), 12},
		{gtx.Dp(14), gtx.Dp(6), 6},
	}
	for _, l := range layers {
		r := image.Rect(-l.spread, -l.spread+l.dy, sz.X+l.spread, sz.Y+l.spread+l.dy)
		paint.FillShape(gtx.Ops, color.NRGBA{A: l.a},
			clip.UniformRRect(r, radius+l.spread).Op(gtx.Ops))
	}
}

func (m AnchoredMenu) Surface(gtx layout.Context, tag event.Tag, content layout.Widget) layout.Dimensions {
	minW := gtx.Dp(unit.Dp(float32(m.MinWidthDp)))

	measGtx := gtx
	measGtx.Constraints.Min = image.Point{}
	measGtx.Constraints.Max.Y = 1 << 24
	rm := op.Record(measGtx.Ops)
	nat := content(measGtx)
	rm.Stop()

	w := nat.Size.X
	if w < minW {
		w = minW
	}
	if max := gtx.Constraints.Max.X; max > 0 && w > max {
		w = max
	}

	cGtx := gtx
	cGtx.Constraints.Min = image.Pt(w, 0)
	cGtx.Constraints.Max.X = w
	cGtx.Constraints.Max.Y = 1 << 24
	rec := op.Record(cGtx.Ops)
	dims := content(cGtx)
	call := rec.Stop()

	sz := image.Pt(w, dims.Size.Y)
	radius := gtx.Dp(unit.Dp(MenuRadiusDp))

	MenuShadow(gtx, sz)
	paint.FillShape(gtx.Ops, m.Colors.Surface,
		clip.UniformRRect(image.Rectangle{Max: sz}, radius).Op(gtx.Ops))

	if tag != nil {
		st := clip.Rect{Max: sz}.Push(gtx.Ops)
		event.Op(gtx.Ops, tag)
		st.Pop()
		for {
			if _, ok := gtx.Event(pointer.Filter{Target: tag, Kinds: pointer.Press}); !ok {
				break
			}
		}
	}

	st := clip.UniformRRect(image.Rectangle{Max: sz}, radius).Push(gtx.Ops)
	call.Add(gtx.Ops)
	st.Pop()

	bw := float32(gtx.Dp(unit.Dp(MenuBorderDp)))
	paint.FillShape(gtx.Ops, m.Colors.Border, clip.Stroke{
		Path:  clip.UniformRRect(image.Rectangle{Max: sz}, radius).Path(gtx.Ops),
		Width: bw,
	}.Op())

	return layout.Dimensions{Size: sz}
}

func (m AnchoredMenu) itemsContent(entries []MenuEntry) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		rowMinX := gtx.Constraints.Min.X
		pad := unit.Dp(MenuListPadDp)
		return layout.Inset{Top: pad, Bottom: pad}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
			children := make([]layout.FlexChild, len(entries))
			for i := range entries {
				it := entries[i]
				children[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					gtx.Constraints.Min.X = rowMinX
					return m.row(gtx, it)
				})
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
		})
	}
}

func (m AnchoredMenu) List(gtx layout.Context, tag event.Tag, entries []MenuEntry) layout.Dimensions {
	return m.Surface(gtx, tag, m.itemsContent(entries))
}

func (m AnchoredMenu) DeferSurfaceAt(gtx layout.Context, tag event.Tag, anchor MenuAnchor, content layout.Widget) layout.Dimensions {
	rec := op.Record(gtx.Ops)
	mGtx := gtx
	mGtx.Constraints.Min = image.Point{}
	dims := m.Surface(mGtx, tag, content)
	call := rec.Stop()

	pos := anchor.resolve(dims.Size)
	macro := op.Record(gtx.Ops)
	op.Offset(pos).Add(gtx.Ops)
	call.Add(gtx.Ops)
	op.Defer(gtx.Ops, macro.Stop())
	return dims
}

func (m AnchoredMenu) DeferAt(gtx layout.Context, tag event.Tag, anchor MenuAnchor, entries []MenuEntry) layout.Dimensions {
	return m.DeferSurfaceAt(gtx, tag, anchor, m.itemsContent(entries))
}

func (m AnchoredMenu) Row(gtx layout.Context, it MenuEntry) layout.Dimensions {
	return m.row(gtx, it)
}

func (m AnchoredMenu) row(gtx layout.Context, it MenuEntry) layout.Dimensions {
	if it.Separator {
		return m.divider(gtx)
	}

	th := m.Theme
	txtCol := m.Colors.Fg
	icoCol := m.Colors.Fg
	switch {
	case it.Disabled:
		txtCol, icoCol = m.Colors.Disabled, m.Colors.Disabled
	case it.Danger:
		txtCol, icoCol = m.Colors.Danger, m.Colors.Danger
	case it.LabelCol != (color.NRGBA{}):
		txtCol, icoCol = it.LabelCol, it.LabelCol
	}

	body := func(gtx layout.Context) layout.Dimensions {
		fill := gtx.Constraints.Min.X > 0
		w := gtx.Constraints.Min.X

		label := func(gtx layout.Context) layout.Dimensions {
			gtx.Constraints.Min.Y = 0
			lbl := material.Label(th, unit.Sp(12), it.Label)
			if it.Mono && m.MonoFace != "" {
				lbl.Font.Typeface = m.MonoFace
			}
			lbl.Color = txtCol
			lbl.MaxLines = 1
			lbl.Truncator = "…"
			lbl.LineHeightScale = 1.0
			if it.Bold {
				lbl.Font.Weight = font.Bold
			}
			return lbl.Layout(gtx)
		}
		shortcut := func(gtx layout.Context) layout.Dimensions {
			if it.Shortcut == "" {
				return layout.Dimensions{}
			}
			return layout.Inset{Left: unit.Dp(16)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				lbl := material.Label(th, unit.Sp(11), it.Shortcut)
				lbl.Color = m.Colors.Muted
				lbl.MaxLines = 1
				return lbl.Layout(gtx)
			})
		}

		hovered := it.Click != nil && it.Click.Hovered() && !it.Disabled
		rowContent := func(gtx layout.Context) layout.Dimensions {
			if fill {
				gtx.Constraints.Min.X = w
			} else {
				gtx.Constraints.Min.X = 0
			}
			return layout.Inset{
				Top:    unit.Dp(MenuRowPadVDp),
				Bottom: unit.Dp(MenuRowPadVDp),
				Left:   unit.Dp(MenuRowPadHDp),
				Right:  unit.Dp(MenuRowPadHDp),
			}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				gutter := layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					g := gtx.Dp(unit.Dp(MenuGutterDp))
					gtx.Constraints.Min = image.Pt(g, g)
					gtx.Constraints.Max = image.Pt(g, g)
					switch {
					case it.Checked:
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							sz := gtx.Dp(unit.Dp(14))
							gtx.Constraints.Min = image.Pt(sz, sz)
							if m.CheckIcon == nil {
								return layout.Dimensions{Size: image.Pt(sz, sz)}
							}
							return m.CheckIcon.Layout(gtx, icoCol)
						})
					case it.Icon != nil:
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							sz := gtx.Dp(unit.Dp(15))
							gtx.Constraints.Min = image.Pt(sz, sz)
							return it.Icon.Layout(gtx, icoCol)
						})
					default:
						return layout.Dimensions{Size: image.Pt(g, g)}
					}
				})
				spacer := layout.Rigid(layout.Spacer{Width: unit.Dp(8)}.Layout)
				flex := layout.Flex{Axis: layout.Horizontal, Alignment: layout.Middle}
				if fill {
					return flex.Layout(gtx,
						gutter, spacer,
						layout.Flexed(1, label),
						layout.Rigid(shortcut),
					)
				}
				return flex.Layout(gtx,
					gutter, spacer,
					layout.Rigid(label),
					layout.Rigid(shortcut),
				)
			})
		}

		return layout.Stack{}.Layout(gtx,
			layout.Expanded(func(gtx layout.Context) layout.Dimensions {
				if hovered {
					paint.FillShape(gtx.Ops, m.Colors.Hover,
						clip.UniformRRect(image.Rectangle{Max: gtx.Constraints.Min}, gtx.Dp(unit.Dp(MenuRowRadiusDp))).Op(gtx.Ops))
				}
				if it.Disabled {
					pointer.CursorDefault.Add(gtx.Ops)
				} else {
					pointer.CursorPointer.Add(gtx.Ops)
				}
				return layout.Dimensions{Size: gtx.Constraints.Min}
			}),
			layout.Stacked(rowContent),
		)
	}

	if it.Disabled || it.Click == nil {
		return body(gtx)
	}
	return material.Clickable(gtx, it.Click, body)
}

func (m AnchoredMenu) divider(gtx layout.Context) layout.Dimensions {
	w := gtx.Constraints.Min.X
	vpad := gtx.Dp(unit.Dp(4))
	hpad := gtx.Dp(unit.Dp(8))
	line := gtx.Dp(unit.Dp(1))
	if line < 1 {
		line = 1
	}
	defer op.Offset(image.Pt(hpad, vpad)).Push(gtx.Ops).Pop()
	lw := w - 2*hpad
	if lw < 0 {
		lw = 0
	}
	paint.FillShape(gtx.Ops, m.Colors.Divider, clip.Rect{Max: image.Pt(lw, line)}.Op())
	return layout.Dimensions{Size: image.Pt(w, line+2*vpad)}
}
