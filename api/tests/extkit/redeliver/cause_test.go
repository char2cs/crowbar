package redeliver_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
)

func TestRedeliverRefusesAnEventItCannotCause(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Events = []string{"setting.changed"}
	require.ErrorIs(t, redeliver.Redeliver(ctx, sess, subj), redeliver.ErrNoCause)
}
