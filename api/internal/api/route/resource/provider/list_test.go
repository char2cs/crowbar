package provider_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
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
			fake:       &fakeEngine{choices: []domain.AgentProvider{{ID: "claude", DisplayName: "Claude", Enabled: true}}},
			wantStatus: http.StatusOK,
			wantBody:   `"displayName":"Claude"`,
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
