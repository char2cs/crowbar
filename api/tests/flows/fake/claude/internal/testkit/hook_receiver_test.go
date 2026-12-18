package testkit_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"
)

func TestHookReceiverServe(t *testing.T) {
	tests := []struct {
		name       string
		receiver   *testkit.HookReceiver
		wantStatus int
		wantBody   string
	}{
		{name: "fallback reply", receiver: &testkit.HookReceiver{Fallback: "fallback"}, wantStatus: http.StatusOK, wantBody: "fallback"},
		{name: "queued reply wins", receiver: &testkit.HookReceiver{Fallback: "fallback", Replies: map[string][]string{"stop": {"queued"}}}, wantStatus: http.StatusOK, wantBody: "queued"},
		{name: "explicit status", receiver: &testkit.HookReceiver{Fallback: "no", Status: http.StatusForbidden}, wantStatus: http.StatusForbidden, wantBody: "no"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(tc.receiver)
			defer server.Close()
			response, err := http.Post(server.URL+"/hooks/stop", "application/json", strings.NewReader(`{"a":1}`))
			require.NoError(t, err)
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			require.Equal(t, tc.wantStatus, response.StatusCode)
			require.Equal(t, tc.wantBody, string(body))
			require.Equal(t, []string{"/hooks/stop"}, tc.receiver.Routes)
			require.Equal(t, []string{`{"a":1}`}, tc.receiver.Bodies)
		})
	}
}
