package model

import "image/color"

type emulatorSetter interface {
	SetResponseSink(f func(p []byte))
	SetDefaultBackgroundColor(c color.Color)
	SetDefaultForegroundColor(c color.Color)
}
