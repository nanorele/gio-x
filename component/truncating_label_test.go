package component_test

import (
	"testing"

	"github.com/nanorele/gio/widget/material"

	materials "github.com/nanorele/gio-x/component"
)

func TestTruncatingLabelStyleConversion(t *testing.T) {
	th := material.NewTheme()
	base := material.Body1(th, "the quick brown fox")
	base.MaxLines = 3 // user-set value before conversion

	tls := materials.TruncatingLabelStyle(base)
	if tls.Text != "the quick brown fox" {
		t.Errorf("expected text to survive conversion, got %q", tls.Text)
	}
	if tls.MaxLines != 3 {
		t.Errorf("expected MaxLines to survive conversion before Layout, got %d", tls.MaxLines)
	}
}

func TestTruncatingLabelStyleZeroValue(t *testing.T) {
	// The zero value of TruncatingLabelStyle is also a valid LabelStyle{}
	// — verify constructing one does not panic.
	var tls materials.TruncatingLabelStyle
	if tls.MaxLines != 0 {
		t.Errorf("expected zero-value MaxLines=0, got %d", tls.MaxLines)
	}
	if tls.Text != "" {
		t.Errorf("expected zero-value Text to be empty, got %q", tls.Text)
	}
}
