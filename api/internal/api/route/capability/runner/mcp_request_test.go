package runner_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	mcpaccess "github.com/char2cs/crowbar/api/internal/app/access/mcp"
)

func TestNewRequest_CarriesTokenRunnerServerAndSession(t *testing.T) {
	tests := []struct {
		name   string
		method string
	}{
		{"post", http.MethodPost},
		{"get", http.MethodGet},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeMCP{resp: mcpaccess.DispatchResponse{Send: true}, notices: make(chan []byte)}
			close(access.notices)
			router := newRouter(access, &fakeHooks{}, &fakeAnswers{})

			send(t, router, tc.method, mcpURL, "{}", map[string]string{"Authorization": bearer, "Mcp-Session-Id": "sess-1"})

			require.Len(t, access.got, 1)
			got := access.got[0]
			assert.Equal(t, "tok", got.Token)
			assert.Equal(t, "r1", got.Owner)
			assert.Equal(t, "crw_git", got.Server)
			assert.Equal(t, "sess-1", got.SessionID)
		})
	}
}

func TestNewRequest_RefusesAMissingOrMalformedBearer(t *testing.T) {
	tests := []struct {
		name   string
		method string
		header map[string]string
	}{
		{"post without header", http.MethodPost, nil},
		{"post with basic scheme", http.MethodPost, map[string]string{"Authorization": "Basic abc"}},
		{"post with empty token", http.MethodPost, map[string]string{"Authorization": "Bearer "}},
		{"get without header", http.MethodGet, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			access := &fakeMCP{}
			router := newRouter(access, &fakeHooks{}, &fakeAnswers{})

			rec := send(t, router, tc.method, mcpURL, "{}", tc.header)

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
			assert.Empty(t, access.got)
		})
	}
}
