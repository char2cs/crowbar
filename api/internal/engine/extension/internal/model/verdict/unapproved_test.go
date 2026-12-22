package verdict_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

func TestUnapprovedIsAFailureOfItsOwnType(t *testing.T) {
	var err error = verdict.Unapproved{Reason: "needs approval: fs:read"}

	var unapproved verdict.Unapproved
	var failed fault.Failed

	require.ErrorIs(t, err, fault.ErrFailed)
	require.True(t, errors.As(err, &unapproved))
	require.True(t, errors.As(err, &failed))
	require.EqualError(t, err, "failed: needs approval: fs:read")
}
