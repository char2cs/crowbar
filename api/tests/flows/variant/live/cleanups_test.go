package live_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/double"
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
	var stack live.Cleanups
	var log orderLog
	stack.Add(log.action("first", nil))
	stack.Add(log.action("second", double.ErrBoom))
	stack.Add(log.action("third", nil))
	require.ErrorIs(t, stack.Run(context.Background()), double.ErrBoom)
	require.Equal(t, []string{"third", "second", "first"}, log.order)
	require.NoError(t, stack.Run(context.Background()))
	require.Len(t, log.order, 3)
}
