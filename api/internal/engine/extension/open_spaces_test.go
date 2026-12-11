package extension

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenSpaces(t *testing.T) {
	tests := []struct {
		name string
		run  func(o *openSpaces)
		want []string
	}{
		{"starts empty", func(o *openSpaces) {}, nil},
		{"lists added spaces in order", func(o *openSpaces) {
			o.add("b")
			o.add("a")
		}, []string{"a", "b"}},
		{"adding twice keeps one", func(o *openSpaces) {
			o.add("a")
			o.add("a")
		}, []string{"a"}},
		{"removes a closed space", func(o *openSpaces) {
			o.add("a")
			o.add("b")
			o.remove("a")
		}, []string{"b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			held := newOpenSpaces()
			tt.run(held)

			require.Equal(t, tt.want, held.list())
		})
	}
}
