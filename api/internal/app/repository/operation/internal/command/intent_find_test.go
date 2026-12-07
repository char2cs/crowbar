package command

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func TestOpenByThread(t *testing.T) {
	t.Parallel()

	tests := []openByThreadCase{
		{name: "open, lapsed and kept thread.create operations", thread: "thread-1", want: []string{runningID, lapsedID, createID, lapsedNew}},
		{name: "another thread has none", thread: "thread-2", want: []string{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

type openByThreadCase struct {
	name   string
	thread domain.ThreadID
	want   []string
}

func (c openByThreadCase) check(t *testing.T) {
	t.Parallel()

	ops, _ := seeded(t)

	got, err := OpenByThread(context.Background(), ops, c.thread)

	require.NoError(t, err)
	assert.Equal(t, c.want, idsOf(got))
}
