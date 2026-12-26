package query_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/query"
	domainthread "github.com/char2cs/crowbar/api/internal/domain/thread"
)

func TestOpenByThread(t *testing.T) {
	t.Parallel()

	tests := []openByThreadCase{
		{name: "open, lapsed and kept thread.create operations", thread: "thread-1", want: []string{RunningID, LapsedID, CreateID, LapsedNew}},
		{name: "another thread has none", thread: "thread-2", want: []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type openByThreadCase struct {
	name   string
	thread domainthread.ID
	want   []string
}

func (c openByThreadCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := Seeded(t)

	got, err := query.OpenByThread(context.Background(), ops, c.thread)

	require.NoError(t, err)
	assert.Equal(t, c.want, idsOf(got))
}
