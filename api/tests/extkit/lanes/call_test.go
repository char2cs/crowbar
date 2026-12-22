package lanes_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/client"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/lanes"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/stretchr/testify/require"
)

func TestLanesReportsACallTheEngineRefuses(t *testing.T) {
	t.Parallel()
	ctx, sess := crowbar.CasesSession(t, "")
	slow := session.Action{ID: "slow", Origin: session.OriginUser}
	refused := session.Action{ID: "refused", Origin: session.OriginUser}
	err := lanes.Lanes(ctx, sess, crowbar.CasesSubject("sample"), slow, refused)
	require.ErrorIs(t, err, client.ErrCall)
}
