package component

import "github.com/nanorele/gio/widget/material"

// PlatformTooltip creates a tooltip styled for desktop platforms.
func PlatformTooltip(th *material.Theme, text string) Tooltip {
	return DesktopTooltip(th, text)
}
