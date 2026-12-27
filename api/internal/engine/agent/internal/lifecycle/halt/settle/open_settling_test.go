package settle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/halt/settle"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/ledger"
)

type openChats struct {
	ledger.Sweep
	ids []string
	err error
}

func (o openChats) OpenChats(
	context.Context,
) (
	[]string,
	error,
) {
	return o.ids, o.err
}

type countedStale struct {
	settled []string
}

func (c *countedStale) Settle(
	_ context.Context,
	threadID string,
) error {
	c.settled = append(c.settled, threadID)
	return nil
}

func TestOpenSettle(t *testing.T) {
	errRead := errors.New("disk")
	tests := []struct {
		name string
		open openChats
		want []string
		err  error
	}{
		{name: "a thread with open work is settled", open: openChats{ids: []string{"t0", "t1"}}, want: []string{"t1"}},
		{name: "a thread at rest is left unread", open: openChats{ids: []string{"t0"}}},
		{name: "an unreadable list is reported", open: openChats{err: errRead}, err: errRead},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stale := &countedStale{}

			err := settle.NewOpen(tt.open, stale).Settle(t.Context(), "t1")

			require.ErrorIs(t, err, tt.err)
			require.Equal(t, tt.want, stale.settled)
		})
	}
}
