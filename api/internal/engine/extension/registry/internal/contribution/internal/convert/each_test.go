package convert_test

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/convert"
)

func TestEach(t *testing.T) {
	tests := []struct {
		name  string
		items []int
		want  []string
	}{
		{name: "keeps order", items: []int{3, 1, 2}, want: []string{"3", "1", "2"}},
		{name: "empty stays nil", items: nil, want: nil},
		{name: "empty slice stays nil", items: []int{}, want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, convert.Each(tt.items, strconv.Itoa))
		})
	}
}
