package lane_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/lane"
)

func TestLimitsReportsAStatusItCannotRead(t *testing.T) {
	t.Parallel()
	ctx, sess := crowbar.CasesSession(t, "bad-status")
	require.ErrorContains(t, lane.Limits(ctx, sess, crowbar.CasesSubject("faulty")), "decode status")
}
