package broker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
)

func TestSystemClock(t *testing.T) {
	select {
	case <-broker.SystemClock().After(0):
	case <-t.Context().Done():
		require.Fail(t, "timer did not fire")
	}
}
