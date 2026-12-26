package spec

import "math"

const (
	defaultCols            = 80
	defaultRows            = 24
	defaultScrollbackLines = 10000
)

type Size struct {
	Cols            int
	Rows            int
	ScrollbackLines int
}

func Resolve(
	p Params,
) (
	size Size,
	redraw []byte,
) {
	if p.Blob != nil {
		header, body := ParseBlob(p.Blob)
		return resolved(header), body
	}
	return resolved(Size{Cols: p.Cols, Rows: p.Rows, ScrollbackLines: p.ScrollbackLines}), nil
}

func resolved(
	raw Size,
) Size {
	return Size{
		Cols:            clampDimension(raw.Cols, defaultCols),
		Rows:            clampDimension(raw.Rows, defaultRows),
		ScrollbackLines: scrollback(raw.ScrollbackLines),
	}
}

func clampDimension(
	n int,
	fallback int,
) int {
	if n <= 0 {
		return fallback
	}
	return min(n, math.MaxUint16)
}

func scrollback(
	n int,
) int {
	if n <= 0 {
		return defaultScrollbackLines
	}
	return n
}
