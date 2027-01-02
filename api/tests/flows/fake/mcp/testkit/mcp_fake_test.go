package testkit_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/mcp/testkit"
)

func TestMCPFakeServe(t *testing.T) {
	tests := []struct {
		name         string
		style        string
		request      string
		wantStatus   int
		wantContains string
	}{
		{name: "notification is accepted", style: testkit.ReplyJSON, request: `{"method":"notifications/initialized"}`, wantStatus: http.StatusAccepted},
		{name: "tools list", style: testkit.ReplyJSON, request: `{"id":1,"method":"tools/list"}`, wantStatus: http.StatusOK, wantContains: `{"name":"branch_out"}`},
		{name: "tools call", style: testkit.ReplyJSON, request: `{"id":2,"method":"tools/call","params":{"name":"branch_out","arguments":{"a":1}}}`, wantStatus: http.StatusOK, wantContains: `"text":"done"`},
		{name: "failing tool", style: testkit.ReplyJSON, request: `{"id":3,"method":"tools/call","params":{"name":"explode"}}`, wantStatus: http.StatusOK, wantContains: `"message":"boom"`},
		{name: "event stream", style: testkit.ReplyEvents, request: `{"id":4,"method":"initialize"}`, wantStatus: http.StatusOK, wantContains: "event: message"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fake, server := testkit.NewMCPFake(t, tc.style, "branch_out")
			status, text := post(t, server.URL, tc.request)
			require.Equal(t, tc.wantStatus, status)
			require.Contains(t, text, tc.wantContains)
			require.Len(t, fake.Methods, 1)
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
