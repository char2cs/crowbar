package step

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/ident"
)

func TestStep_IDCarriesNumberAndName(t *testing.T) {
	s := Step{Number: 7, Name: "chat-types"}

	assert.Equal(t, ident.ID{Number: 7, Name: "chat-types"}, s.ID())
}

func TestStep_Bumps(t *testing.T) {
	tests := []struct {
		name     string
		from, to int
		want     bool
	}{
		{name: "one layout up", from: 0, to: 1, want: true},
		{name: "within a layout", from: 2, to: 2},
		{name: "two layouts up", from: 0, to: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, Step{From: tc.from, To: tc.to}.Bumps())
		})
	}
}
