package session

import "image/color"

type Option func(*spawnParams)

func WithTheme(
	bg color.Color,
	fg color.Color,
) Option {
	return func(p *spawnParams) {
		p.ThemeBg, p.ThemeFg = bg, fg
	}
}
