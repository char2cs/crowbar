package provider_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/require"
)

type listCase struct {
	name       string
	fake       *fakeEngine
	wantStatus int
	wantBody   string
}

func TestListAnswers(t *testing.T) {
	tests := []listCase{
		{
			name:       "resolved providers are served as views",
			fake:       &fakeEngine{choices: []agent.Provider{{ID: "claude", DisplayName: "Claude", Enabled: true}}},
			wantStatus: http.StatusOK,
			wantBody:   `"displayName":"Claude"`,
		},
		{
			name:       "a provider the user added says so",
			fake:       &fakeEngine{choices: []agent.Provider{{ID: "mine", Custom: true}}},
			wantStatus: http.StatusOK,
			wantBody:   `"custom":true`,
		},
		{
			name:       "a provider that takes tools says so",
			fake:       &fakeEngine{choices: []agent.Provider{{ID: "claude", MCPSupported: true}}},
			wantStatus: http.StatusOK,
			wantBody:   `"mcpSupported":true`,
		},
		{
			name:       "a provider that takes none says so",
			fake:       &fakeEngine{choices: []agent.Provider{{ID: "mine"}}},
			wantStatus: http.StatusOK,
			wantBody:   `"mcpSupported":false`,
		},
		{
			name:       "a shipped provider says it is not",
			fake:       &fakeEngine{choices: []agent.Provider{{ID: "claude"}}},
			wantStatus: http.StatusOK,
			wantBody:   `"custom":false`,
		},
		{name: "no providers is an empty list", fake: &fakeEngine{}, wantStatus: http.StatusOK, wantBody: `"data":[]`},
		{name: "engine failure is reported", fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodGet, "/providers", "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
