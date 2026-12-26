package timer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/operation/internal/command/timer"
)

type failingAnswers struct {
	fail error
}

func (f failingAnswers) Expire(
	context.Context,
) (
	int64,
	error,
) {
	return 0, f.fail
}

func TestAnsweredReportsAFailedSweep(
	t *testing.T,
) {
	broken := errors.New("disk")

	require.ErrorIs(t, timer.Answered(failingAnswers{fail: broken}).Expire(t.Context(), time.Time{}), broken)
	require.NoError(t, timer.Answered(failingAnswers{}).Expire(t.Context(), time.Time{}))
}
