package verdict_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestOffReadsAsUnavailable(t *testing.T) {
	var err error = verdict.Off{Reason: "Demo is off"}

	var off verdict.Off
	var unavailable fault.Unavailable

	require.ErrorIs(t, err, fault.ErrUnavailable)
	require.ErrorAs(t, err, &off)
	require.ErrorAs(t, err, &unavailable)
	require.Equal(t, "Demo is off", unavailable.Reason)
	require.EqualError(t, err, fault.Unavailable{Reason: "Demo is off"}.Error())
}
