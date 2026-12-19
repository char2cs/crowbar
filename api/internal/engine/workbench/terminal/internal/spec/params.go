package spec

import "image/color"

type Params struct {
	Cols            int
	Rows            int
	ScrollbackLines int
	Blob            []byte
	ThemeBg         color.Color
	ThemeFg         color.Color
}

func NewParams(
	cols int,
	rows int,
	scrollbackLines int,
	opts []Option,
) (p Params) {
	p = Params{Cols: cols, Rows: rows, ScrollbackLines: scrollbackLines}
	for _, o := range opts {
		o(&p)
	}
	return p
}
