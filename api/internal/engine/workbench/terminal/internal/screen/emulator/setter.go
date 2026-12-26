package emulator

import "image/color"

type Setter interface {
	SetResponseSink(f func(p []byte))
	SetDefaultBackgroundColor(c color.Color)
	SetDefaultForegroundColor(c color.Color)
}
