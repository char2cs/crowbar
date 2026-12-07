package wacogo

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCrashError(t *testing.T) {
	cause := errors.New("trap")
	err := error(&InstanceCrashError{Action: "action", Cause: cause})
	require.ErrorIs(t, err, cause)
	require.Equal(t, "action crashed: trap", err.Error())
}
