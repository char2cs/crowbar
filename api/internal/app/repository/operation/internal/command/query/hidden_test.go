package query_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/fact"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/intent"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/spy"
)

func TestHiddenTargets(t *testing.T) {
	t.Parallel()

	tests := []hiddenCase{
		{name: "none while no unfinished operation stores an action"},
		{name: "names the target of an unfinished stored action", store: []string{spy.RunningID}, want: []fact.Subject{{Space: spy.TestSpace, Folder: "folder-a"}}},
		{name: "a lapsed stored action stays hidden", store: []string{spy.LapsedID}, want: []fact.Subject{{Space: spy.TestSpace, Folder: "folder-b"}}},
		{name: "a stored thread.create action hides nothing", store: []string{spy.LapsedNew, spy.CreateID}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type hiddenCase struct {
	name  string
	store []string
	want  []fact.Subject
}

func (c hiddenCase) check(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	ops, clock := spy.Seeded(t)
	for _, id := range c.store {
		require.NoError(t, intent.StoreIntent(ctx, ops, clock, id, spy.ConfirmedDelete()))
	}

	got, err := query.HiddenTargets(ctx, ops)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}
