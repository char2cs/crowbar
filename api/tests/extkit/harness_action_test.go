package extkit_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestAct(t *testing.T) {
	ctx, session := openSession(t)
	value, err := session.Act(ctx, "sample", extkit.HarnessAction{
		ID:     "ping",
		Origin: extkit.OriginPage,
		Values: json.RawMessage(`{"n":1}`),
	})
	require.NoError(t, err)
	require.Equal(t, "did-ping", value)
}

func TestActRefused(t *testing.T) {
	ctx, session := openSession(t)
	_, err := session.Act(ctx, "sample", extkit.HarnessAction{ID: "refused", Origin: extkit.OriginUser})
	var refused *extkit.HarnessCallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, "conflict", refused.Code)
}

func TestStatus(t *testing.T) {
	ctx, session := openSession(t)
	status, err := session.Status(ctx, "sample")
	require.NoError(t, err)
	require.JSONEq(t, `{"state":"on"}`, string(status))
}
