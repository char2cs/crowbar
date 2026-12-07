package session

import "image/color"

type spawnParams struct {
	Cols            int
	Rows            int
	ScrollbackLines int
	Blob            []byte
	ThemeBg         color.Color
	ThemeFg         color.Color
}
