package crash

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestError(t *testing.T) {
	cause := errors.New("trap")
	err := error(&Error{Action: "action", Cause: cause})
	require.ErrorIs(t, err, cause)
	require.Equal(t, "action crashed: trap", err.Error())
}
