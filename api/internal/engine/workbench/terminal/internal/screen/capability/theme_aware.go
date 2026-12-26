package capability

import "image/color"

type ThemeAware interface {
	SetDefaultColors(bg, fg color.Color)
	ThemeNotifyEnabled() bool
}
