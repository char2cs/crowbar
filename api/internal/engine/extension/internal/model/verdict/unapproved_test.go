package verdict_test

import (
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
	require.ErrorAs(t, err, &unapproved)
	require.ErrorAs(t, err, &failed)
	require.EqualError(t, err, "failed: needs approval: fs:read")
}
