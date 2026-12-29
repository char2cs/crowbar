package descriptor_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type reportsCase struct {
	name       string
	fake       *fakeEngine
	wantStatus int
	wantBody   string
}

func TestReportsAnswers(t *testing.T) {
	tests := []reportsCase{
		{
			name:       "reports are served",
			fake:       &fakeEngine{reports: []descriptor.Report{{ID: "claude", Source: "embedded"}}},
			wantStatus: http.StatusOK,
			wantBody:   `"source":"embedded"`,
		},
		{
			name:       "a report says whether the user added the descriptor",
			fake:       &fakeEngine{reports: []descriptor.Report{{ID: "mine", Custom: true}}},
			wantStatus: http.StatusOK,
			wantBody:   `"custom":true`,
		},
		{name: "engine failure is reported", fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodGet, "/providers/descriptors", "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
