package spec

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewParams(t *testing.T) {
	tests := []struct {
		name string
		opts []Option
		want Params
	}{
		{name: "geometry only", want: Params{Cols: 80, Rows: 24, ScrollbackLines: 500}},
		{
			name: "options are applied in order",
			opts: []Option{
				func(p *Params) { p.Cols = 1 },
				func(p *Params) { p.Cols += 1 },
			},
			want: Params{Cols: 2, Rows: 24, ScrollbackLines: 500},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, NewParams(80, 24, 500, tt.opts))
		})
	}
}
