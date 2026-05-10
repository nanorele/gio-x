package colorpicker

import (
	"image/color"
	"testing"
)

// TestNewMuxStateEmpty verifies that NewMuxState handles the no-options case
// without panicking and returns an empty, well-formed state.
func TestNewMuxStateEmpty(t *testing.T) {
	s := NewMuxState()
	if s.Options == nil {
		t.Fatalf("expected non-nil Options map")
	}
	if s.OrderedOptions == nil {
		t.Fatalf("expected non-nil OrderedOptions slice")
	}
	if len(s.Options) != 0 {
		t.Errorf("expected 0 entries in Options, got %d", len(s.Options))
	}
	if len(s.OrderedOptions) != 0 {
		t.Errorf("expected 0 entries in OrderedOptions, got %d", len(s.OrderedOptions))
	}
	if s.Enum.Value != "" {
		t.Errorf("expected empty initial Enum.Value, got %q", s.Enum.Value)
	}
	if c := s.Color(); c != nil {
		t.Errorf("expected nil Color() when no options, got %+v", c)
	}
}

// TestNewMuxStateOptions verifies that NewMuxState correctly registers each
// option, preserves order, and selects the first option as the default.
func TestNewMuxStateOptions(t *testing.T) {
	red := &color.NRGBA{R: 255, A: 255}
	green := &color.NRGBA{G: 255, A: 255}
	blue := &color.NRGBA{B: 255, A: 255}

	s := NewMuxState(
		MuxOption{Label: "red", Value: red},
		MuxOption{Label: "green", Value: green},
		MuxOption{Label: "blue", Value: blue},
	)

	wantOrder := []string{"red", "green", "blue"}
	if len(s.OrderedOptions) != len(wantOrder) {
		t.Fatalf("expected %d ordered options, got %d", len(wantOrder), len(s.OrderedOptions))
	}
	for i, label := range wantOrder {
		if s.OrderedOptions[i] != label {
			t.Errorf("OrderedOptions[%d] = %q, want %q", i, s.OrderedOptions[i], label)
		}
	}

	if s.Options["red"] != red || s.Options["green"] != green || s.Options["blue"] != blue {
		t.Errorf("Options map did not preserve pointer identity")
	}

	if s.Enum.Value != "red" {
		t.Errorf("expected Enum.Value to default to first label %q, got %q", "red", s.Enum.Value)
	}
	if got := s.Color(); got != red {
		t.Errorf("expected Color() to return first option pointer, got %+v", got)
	}
}

// TestMuxStateColorSwitch verifies that Color() reflects changes to Enum.Value.
func TestMuxStateColorSwitch(t *testing.T) {
	a := &color.NRGBA{R: 1, A: 255}
	b := &color.NRGBA{G: 2, A: 255}
	s := NewMuxState(
		MuxOption{Label: "a", Value: a},
		MuxOption{Label: "b", Value: b},
	)
	if s.Color() != a {
		t.Fatalf("expected initial Color() to be a, got %+v", s.Color())
	}
	s.Enum.Value = "b"
	if s.Color() != b {
		t.Fatalf("expected Color() after switch to be b, got %+v", s.Color())
	}
	s.Enum.Value = "missing"
	if s.Color() != nil {
		t.Fatalf("expected Color() for unknown key to be nil, got %+v", s.Color())
	}
}

// TestStateColorGetters verifies the Red/Green/Blue/Alpha accessors compute
// correct uint8 values from the underlying float widgets.
func TestStateColorGetters(t *testing.T) {
	cases := []struct {
		name                   string
		r, g, b, a             float32
		wantR, wantG, wantB, wantA uint8
	}{
		{"zero", 0, 0, 0, 0, 0, 0, 0, 0},
		{"max", 1, 1, 1, 1, 255, 255, 255, 255},
		{"half", 0.5, 0.5, 0.5, 0.5, 127, 127, 127, 127},
		{"mixed", 1, 0, 1, 0, 255, 0, 255, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s State
			s.R.Value = tc.r
			s.G.Value = tc.g
			s.B.Value = tc.b
			s.A.Value = tc.a
			if got := s.Red(); got != tc.wantR {
				t.Errorf("Red() = %d, want %d", got, tc.wantR)
			}
			if got := s.Green(); got != tc.wantG {
				t.Errorf("Green() = %d, want %d", got, tc.wantG)
			}
			if got := s.Blue(); got != tc.wantB {
				t.Errorf("Blue() = %d, want %d", got, tc.wantB)
			}
			if got := s.Alpha(); got != tc.wantA {
				t.Errorf("Alpha() = %d, want %d", got, tc.wantA)
			}
			want := color.NRGBA{R: tc.wantR, G: tc.wantG, B: tc.wantB, A: tc.wantA}
			if got := s.Color(); got != want {
				t.Errorf("Color() = %+v, want %+v", got, want)
			}
		})
	}
}

// TestStateSetColor verifies that SetColor updates internal float values such
// that the getters return the original uint8 values, and that the editor text
// reflects the RGB hex code.
func TestStateSetColor(t *testing.T) {
	cases := []color.NRGBA{
		{R: 0, G: 0, B: 0, A: 0},
		{R: 255, G: 255, B: 255, A: 255},
		{R: 16, G: 32, B: 64, A: 128},
		{R: 171, G: 205, B: 239, A: 255}, // 0xABCDEF
	}
	for _, c := range cases {
		t.Run(hexOf(c), func(t *testing.T) {
			var s State
			s.SetColor(c)
			if got := s.Red(); got != c.R {
				t.Errorf("Red() = %d, want %d", got, c.R)
			}
			if got := s.Green(); got != c.G {
				t.Errorf("Green() = %d, want %d", got, c.G)
			}
			if got := s.Blue(); got != c.B {
				t.Errorf("Blue() = %d, want %d", got, c.B)
			}
			if got := s.Alpha(); got != c.A {
				t.Errorf("Alpha() = %d, want %d", got, c.A)
			}
			// Editor should hold the 6-char hex of R,G,B (alpha excluded).
			want := hexOf(c)
			if got := s.Editor.Text(); got != want {
				t.Errorf("Editor.Text() = %q, want %q", got, want)
			}
		})
	}
}

func hexOf(c color.NRGBA) string {
	const hexDigits = "0123456789abcdef"
	b := []byte{c.R, c.G, c.B}
	out := make([]byte, 6)
	for i, v := range b {
		out[i*2] = hexDigits[v>>4]
		out[i*2+1] = hexDigits[v&0x0f]
	}
	return string(out)
}

// TestValueString verifies the leading-space padding for the slider value
// labels.
func TestValueString(t *testing.T) {
	cases := []struct {
		in   uint8
		want string
	}{
		{0, "  0"},
		{1, "  1"},
		{9, "  9"},
		{10, " 10"},
		{99, " 99"},
		{100, "100"},
		{255, "255"},
	}
	for _, tc := range cases {
		got := valueString(tc.in)
		if got != tc.want {
			t.Errorf("valueString(%d) = %q, want %q", tc.in, got, tc.want)
		}
		if len(got) != 3 {
			t.Errorf("valueString(%d) has length %d, want 3", tc.in, len(got))
		}
	}
}

// TestMaxHelper verifies the local max helper used by the package.
func TestMaxHelper(t *testing.T) {
	cases := []struct{ a, b, want int }{
		{0, 0, 0},
		{1, 2, 2},
		{2, 1, 2},
		{-1, -5, -1},
		{-5, -1, -1},
		{42, 42, 42},
	}
	for _, tc := range cases {
		if got := max(tc.a, tc.b); got != tc.want {
			t.Errorf("max(%d, %d) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

// TestStateSetColorRoundTripEditor ensures that after SetColor the editor
// holds exactly six lower-case hex characters.
func TestStateSetColorRoundTripEditor(t *testing.T) {
	var s State
	s.SetColor(color.NRGBA{R: 0xab, G: 0xcd, B: 0xef, A: 0x12})
	got := s.Editor.Text()
	if got != "abcdef" {
		t.Errorf("Editor.Text() = %q, want %q", got, "abcdef")
	}
}
