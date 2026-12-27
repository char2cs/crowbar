package seat_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/pool/internal/seat"
)

func TestNewWaiter_ReadyHoldsOneGrantWithoutBlocking(t *testing.T) {
	waiter := seat.NewWaiter("a")
	member := &seat.Member{}

	waiter.Ready <- member

	require.Same(t, member, <-waiter.Ready)
}
