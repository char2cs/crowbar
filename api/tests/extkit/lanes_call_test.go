package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestLanesReportsACallTheEngineRefuses(t *testing.T) {
	t.Parallel()
	ctx, session := casesSession(t, "")
	slow := extkit.HarnessAction{ID: "slow", Origin: extkit.OriginUser}
	refused := extkit.HarnessAction{ID: "refused", Origin: extkit.OriginUser}
	err := session.Lanes(ctx, casesSubject("sample"), slow, refused)
	require.ErrorIs(t, err, extkit.ErrCall)
}
