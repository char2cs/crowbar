package crowbar_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/client"
)

func TestCasesSession(t *testing.T) {
	tests := []struct {
		name       string
		mode       string
		action     string
		wantValue  string
		wantStatus int
	}{
		{name: "a quick call answers", action: "quick", wantValue: "quick"},
		{name: "a refused call conflicts", action: "refused", wantStatus: http.StatusConflict},
		{name: "a guarded call needs its grant", action: "guarded", wantStatus: http.StatusForbidden},
		{name: "a tolerant engine lets a limit pass", mode: "tolerant", action: "faulty.loop", wantValue: "fine"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			value, err := sess.Act(ctx, crowbar.CasesSubject("sample").ID, session.Action{ID: tt.action, Origin: session.OriginUser})
			require.Equal(t, tt.wantValue, value)
			requireStatus(t, err, tt.wantStatus)
		})
	}
}

func requireStatus(
	t *testing.T,
	err error,
	status int,
) {
	t.Helper()
	if status == 0 {
		require.NoError(t, err)
		return
	}
	var refused *client.CallError
	require.ErrorAs(t, err, &refused)
	require.Equal(t, status, refused.Status)
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
