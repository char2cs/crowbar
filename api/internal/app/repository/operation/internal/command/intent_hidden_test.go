package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHiddenTargets(t *testing.T) {
	t.Parallel()

	tests := []hiddenCase{
		{name: "none while no unfinished operation stores an action"},
		{name: "names the target of an unfinished stored action", store: []string{runningID}, want: []Subject{{Space: testSpace, Folder: "folder-a"}}},
		{name: "a lapsed stored action stays hidden", store: []string{lapsedID}, want: []Subject{{Space: testSpace, Folder: "folder-b"}}},
		{name: "a stored thread.create action hides nothing", store: []string{lapsedNew, createID}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type hiddenCase struct {
	name  string
	store []string
	want  []Subject
}

func (c hiddenCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, clock := seeded(t)
	for _, id := range c.store {
		require.NoError(t, StoreIntent(ctx, ops, clock, id, confirmedDelete()))
	}

	got, err := HiddenTargets(ctx, ops)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}
