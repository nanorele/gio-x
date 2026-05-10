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

func newMLGtx() layout.Context {
	ops := new(op.Ops)
	return layout.Context{
		Constraints: layout.Constraints{Min: image.Point{}, Max: image.Pt(1000, 1000)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Source:      (&input.Router{}).Source(),
		Now:         time.Time{},
		Locale:      system.Locale{},
		Ops:         ops,
	}
}

func TestSegmentLenNoHeaderFooter(t *testing.T) {
	s := Segment{Range: 5}
	if got := s.Len(); got != 5 {
		t.Errorf("expected len=5, got %d", got)
	}
}

func TestSegmentLenWithHeader(t *testing.T) {
	s := Segment{
		Range:  3,
		Header: func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} },
	}
	if got := s.Len(); got != 4 {
		t.Errorf("expected len=4, got %d", got)
	}
}

func TestSegmentLenWithFooter(t *testing.T) {
	s := Segment{
		Range:  3,
		Footer: func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} },
	}
	if got := s.Len(); got != 4 {
		t.Errorf("expected len=4, got %d", got)
	}
}

func TestSegmentLenWithHeaderAndFooter(t *testing.T) {
	s := Segment{
		Range:  3,
		Header: func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} },
		Footer: func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} },
	}
	if got := s.Len(); got != 5 {
		t.Errorf("expected len=5, got %d", got)
	}
}

func TestSegmentLayoutHeader(t *testing.T) {
	gtx := newMLGtx()
	headerCalled := false
	elementCalled := false
	footerCalled := false
	s := Segment{
		Range: 3,
		Header: func(gtx layout.Context) layout.Dimensions {
			headerCalled = true
			return layout.Dimensions{Size: image.Pt(10, 10)}
		},
		Element: func(gtx layout.Context, idx int) layout.Dimensions {
			elementCalled = true
			return layout.Dimensions{Size: image.Pt(5, 5)}
		},
		Footer: func(gtx layout.Context) layout.Dimensions {
			footerCalled = true
			return layout.Dimensions{Size: image.Pt(7, 7)}
		},
	}
	dims := s.Layout(gtx, 0)
	if !headerCalled || elementCalled || footerCalled {
		t.Errorf("expected only header for index 0, got header=%v element=%v footer=%v",
			headerCalled, elementCalled, footerCalled)
	}
	if dims.Size != image.Pt(10, 10) {
		t.Errorf("expected header size, got %v", dims.Size)
	}
}

func TestSegmentLayoutElementWithHeader(t *testing.T) {
	gtx := newMLGtx()
	var idxSeen int = -1
	s := Segment{
		Range:  3,
		Header: func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} },
		Element: func(gtx layout.Context, idx int) layout.Dimensions {
			idxSeen = idx
			return layout.Dimensions{Size: image.Pt(5, 5)}
		},
	}
	// Index 1 (which is element 0 since header consumes index 0).
	s.Layout(gtx, 1)
	if idxSeen != 0 {
		t.Errorf("expected element to receive index 0, got %d", idxSeen)
	}

	idxSeen = -1
	s.Layout(gtx, 3)
	if idxSeen != 2 {
		t.Errorf("expected element to receive index 2, got %d", idxSeen)
	}
}

func TestSegmentLayoutFooter(t *testing.T) {
	gtx := newMLGtx()
	footerCalled := false
	s := Segment{
		Range: 3,
		Footer: func(gtx layout.Context) layout.Dimensions {
			footerCalled = true
			return layout.Dimensions{Size: image.Pt(7, 7)}
		},
		Element: func(gtx layout.Context, idx int) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(5, 5)}
		},
	}
	// With Range=3 and only Footer (no Header), footer is at index >= Range = 3.
	dims := s.Layout(gtx, 3)
	if !footerCalled {
		t.Errorf("expected footer to be called at index 3")
	}
	if dims.Size != image.Pt(7, 7) {
		t.Errorf("expected footer dims, got %v", dims.Size)
	}
}

func TestMultiListLenEmpty(t *testing.T) {
	ml := MultiList{}
	if got := ml.Len(); got != 0 {
		t.Errorf("expected len=0 for empty MultiList, got %d", got)
	}
}

func TestMultiListLenSum(t *testing.T) {
	header := func(gtx layout.Context) layout.Dimensions { return layout.Dimensions{} }
	ml := MultiList{
		Segment{Range: 3},
		Segment{Range: 2, Header: header},
	}
	// 3 + (2 + 1 header) = 6
	if got := ml.Len(); got != 6 {
		t.Errorf("expected len=6, got %d", got)
	}
}

func TestMultiListLayoutEmpty(t *testing.T) {
	gtx := newMLGtx()
	ml := MultiList{}
	dims := ml.Layout(gtx, 0)
	if dims.Size != (image.Point{}) {
		t.Errorf("expected zero dims for empty MultiList, got %v", dims.Size)
	}
}

func TestMultiListLayoutDispatch(t *testing.T) {
	gtx := newMLGtx()
	type call struct {
		seg int
		idx int
	}
	var got call
	ml := MultiList{
		Segment{
			Range: 2,
			Element: func(gtx layout.Context, idx int) layout.Dimensions {
				got = call{seg: 0, idx: idx}
				return layout.Dimensions{Size: image.Pt(1, 1)}
			},
		},
		Segment{
			Range: 3,
			Element: func(gtx layout.Context, idx int) layout.Dimensions {
				got = call{seg: 1, idx: idx}
				return layout.Dimensions{Size: image.Pt(2, 2)}
			},
		},
	}

	// Index 0: first segment, element 0.
	ml.Layout(gtx, 0)
	if got != (call{seg: 0, idx: 0}) {
		t.Errorf("expected seg=0 idx=0, got %+v", got)
	}

	// Index 1: first segment, element 1.
	ml.Layout(gtx, 1)
	if got != (call{seg: 0, idx: 1}) {
		t.Errorf("expected seg=0 idx=1, got %+v", got)
	}

	// Index 2: second segment, element 0.
	ml.Layout(gtx, 2)
	if got != (call{seg: 1, idx: 0}) {
		t.Errorf("expected seg=1 idx=0, got %+v", got)
	}

	// Index 4: second segment, element 2.
	ml.Layout(gtx, 4)
	if got != (call{seg: 1, idx: 2}) {
		t.Errorf("expected seg=1 idx=2, got %+v", got)
	}
}

func TestMultiListLayoutOutOfRange(t *testing.T) {
	gtx := newMLGtx()
	ml := MultiList{
		Segment{
			Range: 1,
			Element: func(gtx layout.Context, idx int) layout.Dimensions {
				return layout.Dimensions{Size: image.Pt(1, 1)}
			},
		},
	}
	// Out-of-range index returns zero dims rather than panicking.
	dims := ml.Layout(gtx, 5)
	if dims.Size != (image.Point{}) {
		t.Errorf("expected zero dims for out-of-range index, got %v", dims.Size)
	}
}
