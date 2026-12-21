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
			status, text := post(t, server.URL+"/hooks/stop", `{"a":1}`)
			require.Equal(t, tc.wantStatus, status)
			require.Equal(t, tc.wantBody, text)
			require.Equal(t, []string{"/hooks/stop"}, tc.receiver.Routes)
			require.Equal(t, []string{`{"a":1}`}, tc.receiver.Bodies)
		})
	}
}

func post(
	t *testing.T,
	url string,
	body string,
) (
	status int,
	text string,
) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, response.Body.Close()) })
	raw, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, string(raw)
}
