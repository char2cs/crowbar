package testkit_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/testkit"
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
			response, err := http.Post(server.URL, "application/json", strings.NewReader(tc.request))
			require.NoError(t, err)
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			require.Equal(t, tc.wantStatus, response.StatusCode)
			require.Contains(t, string(body), tc.wantContains)
			require.Len(t, fake.Methods, 1)
		})
	}
}
