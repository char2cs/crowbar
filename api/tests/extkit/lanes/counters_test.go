package lanes_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/lanes"
	"github.com/stretchr/testify/require"
)

func TestLimitsReportsAStatusItCannotRead(t *testing.T) {
	t.Parallel()
	ctx, sess := crowbar.CasesSession(t, "bad-status")
	require.ErrorContains(t, lanes.Limits(ctx, sess, crowbar.CasesSubject("faulty")), "decode status")
}
