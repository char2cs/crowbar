package spec

import "image/color"

type Option func(*Params)

func WithTheme(
	bg color.Color,
	fg color.Color,
) Option {
	return func(p *Params) {
		p.ThemeBg, p.ThemeFg = bg, fg
	}
}
