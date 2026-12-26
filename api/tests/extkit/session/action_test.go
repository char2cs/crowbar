package session_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
)

func TestAct(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	value, err := sess.Act(ctx, "sample", session.Action{
		ID:     "ping",
		Origin: session.OriginPage,
		Values: json.RawMessage(`{"n":1}`),
	})
	require.NoError(t, err)
	require.Equal(t, "did-ping", value)
}

func TestActRefused(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	_, err := sess.Act(ctx, "sample", session.Action{ID: "refused", Origin: session.OriginUser})
	var refused *client.CallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, "conflict", refused.Code)
}

func TestStatus(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	status, err := sess.Status(ctx, "sample")
	require.NoError(t, err)
	require.JSONEq(t, `{"state":"on"}`, string(status))
}
