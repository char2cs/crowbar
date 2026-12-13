package command_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type importCase struct {
	name     string
	existing []space.Space
	imported space.Space
	want     []space.Space
	code     problem.Code
}

func TestImport(t *testing.T) {
	carried := space.Space{ID: "s1", Name: "Work", Root: "/work", Icon: space.Icon{Emoji: "x", ImageVersion: 3}, Order: 4}
	tests := []importCase{
		{
			name:     "keeps the carried order and icon",
			imported: carried,
			want:     []space.Space{carried},
		},
		{
			name:     "leaves a space already present untouched",
			existing: []space.Space{{ID: "s1", Name: "Renamed", Root: "/work", Order: 0}},
			imported: carried,
			want:     []space.Space{{ID: "s1", Name: "Renamed", Root: "/work", Order: 0}},
		},
		{
			name:     "adds beside another space",
			existing: []space.Space{{ID: "a", Order: 0}},
			imported: carried,
			want:     []space.Space{{ID: "a", Order: 0}, carried},
		},
		{
			name:     "refuses a space without an id",
			imported: space.Space{Name: "Work"},
			code:     problem.InvalidArgument,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c importCase) check(t *testing.T) {
	exec, store := newExecutor(c.existing...)

	err := exec.Import(context.Background(), c.imported)

	assert.Equal(t, c.code, codeOfOrEmpty(err))
	if c.code != "" {
		return
	}
	require.NoError(t, err)
	assert.Equal(t, c.want, store.rows)
}
