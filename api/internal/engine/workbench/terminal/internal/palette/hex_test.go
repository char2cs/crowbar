package palette

import (
	"image/color"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseHex(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want color.Color
	}{
		{name: "six digits", in: "#102030", want: color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}},
		{name: "three digits expand", in: "#abc", want: color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}},
		{name: "eight digits drop alpha", in: "#10203040", want: color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}},
		{name: "empty", in: "", want: nil},
		{name: "no prefix", in: "102030", want: nil},
		{name: "wrong length", in: "#1020", want: nil},
		{name: "not hex", in: "#gggggg", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assert.Equal(t, tt.want, ParseHex(tt.in)) })
	}
}
