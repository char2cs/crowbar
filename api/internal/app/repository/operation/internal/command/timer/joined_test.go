package timer_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/timer"
)

func TestJoinedRunsEveryExpirerAndKeepsEveryFailure(
	t *testing.T,
) {
	first, second := errors.New("leases"), errors.New("answers")
	expiry := timer.Joined(
		timer.Answered(failingAnswers{fail: first}),
		timer.Answered(failingAnswers{fail: second}),
	)

	err := expiry.Expire(t.Context(), time.Time{})

	require.ErrorIs(t, err, first)
	require.ErrorIs(t, err, second)
}
