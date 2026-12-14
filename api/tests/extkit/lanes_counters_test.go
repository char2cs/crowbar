package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLimitsReportsAStatusItCannotRead(t *testing.T) {
	t.Parallel()
	ctx, session := casesSession(t, "bad-status")
	require.ErrorContains(t, session.Limits(ctx, casesSubject("faulty")), "decode status")
}
