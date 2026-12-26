package live_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
)

type orderLog struct {
	order []string
}

func (l *orderLog) action(
	name string,
	err error,
) func(context.Context) error {
	return func(context.Context) error {
		l.order = append(l.order, name)
		return err
	}
}

func TestCleanupsRunInReverseAndJoinFailures(t *testing.T) {
	errBoom := errors.New("boom")
	var stack live.Cleanups
	var log orderLog
	stack.Add(log.action("first", nil))
	stack.Add(log.action("second", errBoom))
	stack.Add(log.action("third", nil))
	require.ErrorIs(t, stack.Run(context.Background()), errBoom)
	require.Equal(t, []string{"third", "second", "first"}, log.order)
	require.NoError(t, stack.Run(context.Background()))
	require.Len(t, log.order, 3)
}
