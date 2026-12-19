package provider_test

import (
	"net/http"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/agent"

	"github.com/stretchr/testify/require"
)

type replaceCase struct {
	name       string
	body       string
	fake       *fakeEngine
	wantStatus int
	wantBody   string
	wantSaved  []agent.ProviderPreference
}

func TestReplaceSavesPreferencesInOrder(t *testing.T) {
	tests := []replaceCase{
		{
			name:       "order becomes priority",
			body:       `{"providers":[{"id":"codex","disabled":true},{"id":"claude","mcpDisabled":true}]}`,
			fake:       &fakeEngine{choices: []agent.Provider{{ID: "claude"}}},
			wantStatus: http.StatusOK,
			wantBody:   `"id":"claude"`,
			wantSaved: []agent.ProviderPreference{
				{ProviderID: "codex", Priority: 0, Disabled: true},
				{ProviderID: "claude", Priority: 1, MCPDisabled: true},
			},
		},
		{name: "malformed body is refused", body: `{`, fake: &fakeEngine{}, wantStatus: http.StatusBadRequest},
		{name: "duplicate ids are refused", body: `{"providers":[{"id":"a"},{"id":"a"}]}`, fake: &fakeEngine{}, wantStatus: http.StatusBadRequest, wantBody: "twice"},
		{name: "engine failure is reported", body: `{"providers":[{"id":"a"}]}`, fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantSaved: []agent.ProviderPreference{{ProviderID: "a"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodPut, "/providers", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantSaved, tt.fake.saved)
		})
	}
}
