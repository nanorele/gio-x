package component_test

import (
	"testing"

	"github.com/nanorele/gio/widget/material"

	materials "github.com/nanorele/gio-x/component"
)

func TestPlatformTooltipMatchesDesktop(t *testing.T) {
	th := material.NewTheme()
	platform := materials.PlatformTooltip(th, "tip")
	desktop := materials.DesktopTooltip(th, "tip")

	if platform.CornerRadius != desktop.CornerRadius {
		t.Errorf("expected PlatformTooltip CornerRadius (%v) to match DesktopTooltip (%v)",
			platform.CornerRadius, desktop.CornerRadius)
	}
	if platform.Inset != desktop.Inset {
		t.Errorf("expected matching Inset; platform=%+v desktop=%+v",
			platform.Inset, desktop.Inset)
	}
	if platform.Bg != desktop.Bg {
		t.Errorf("expected matching Bg; platform=%+v desktop=%+v",
			platform.Bg, desktop.Bg)
	}
	if platform.Text.Text != desktop.Text.Text {
		t.Errorf("expected matching Text.Text; platform=%q desktop=%q",
			platform.Text.Text, desktop.Text.Text)
	}
}

func TestPlatformTooltipPropagatesText(t *testing.T) {
	th := material.NewTheme()
	tip := materials.PlatformTooltip(th, "this is the message")
	if tip.Text.Text != "this is the message" {
		t.Errorf("expected tooltip text to propagate, got %q", tip.Text.Text)
	}
}
