package spec

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name       string
		params     Params
		want       Size
		wantRedraw string
	}{
		{name: "zero values take the defaults", params: Params{}, want: Size{Cols: 80, Rows: 24, ScrollbackLines: 10000}},
		{name: "explicit values are kept", params: Params{Cols: 100, Rows: 30, ScrollbackLines: 5}, want: Size{Cols: 100, Rows: 30, ScrollbackLines: 5}},
		{name: "dimensions clamp to uint16", params: Params{Cols: math.MaxUint16 + 5, Rows: 7, ScrollbackLines: 1}, want: Size{Cols: math.MaxUint16, Rows: 7, ScrollbackLines: 1}},
		{name: "a blob supplies size and redraw", params: Params{Blob: []byte("CRWB1 90 40 0 123\nbody")}, want: Size{Cols: 90, Rows: 40, ScrollbackLines: 123}, wantRedraw: "body"},
		{name: "a malformed blob falls back to defaults", params: Params{Blob: []byte("garbage")}, want: Size{Cols: 80, Rows: 24, ScrollbackLines: 10000}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, redraw := Resolve(tt.params)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantRedraw, string(redraw))
		})
	}
}
