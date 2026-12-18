package extension

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/space"
	"github.com/stretchr/testify/require"
)

func TestOpenSpaces(t *testing.T) {
	tests := []struct {
		name string
		run  func(o *space.Set)
		want []string
	}{
		{"starts empty", func(o *space.Set) {}, nil},
		{"lists added spaces in order", func(o *space.Set) {
			o.Add("b")
			o.Add("a")
		}, []string{"a", "b"}},
		{"adding twice keeps one", func(o *space.Set) {
			o.Add("a")
			o.Add("a")
		}, []string{"a"}},
		{"removes a closed space", func(o *space.Set) {
			o.Add("a")
			o.Add("b")
			o.Remove("a")
		}, []string{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := space.NewSet()
			tt.run(held)

			require.Equal(t, tt.want, held.List())
		})
	}
}
