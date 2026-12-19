package descriptor_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type uploadCase struct {
	name       string
	body       string
	fake       *fakeEngine
	wantStatus int
	wantBody   string
	wantRaw    string
}

func TestUploadInstallsAndReports(t *testing.T) {
	installed := []descriptor.Report{{ID: "other"}, {ID: "mine", Source: "user"}}
	tests := []uploadCase{
		{
			name:       "installed descriptor answers its report",
			body:       "id: mine\n",
			fake:       &fakeEngine{reports: installed},
			wantStatus: http.StatusOK,
			wantBody:   `"source":"user"`,
			wantRaw:    "id: mine\n",
		},
		{name: "empty body is refused", body: "", fake: &fakeEngine{reports: installed}, wantStatus: http.StatusBadRequest, wantBody: "empty"},
		{
			name:       "body over 1 MB is too large",
			body:       strings.Repeat("a", 1<<20+1),
			fake:       &fakeEngine{reports: installed},
			wantStatus: http.StatusRequestEntityTooLarge,
			wantBody:   "under 1 MB",
		},
		{name: "installed without a report is an internal error", body: "id: mine\n", fake: &fakeEngine{}, wantStatus: http.StatusInternalServerError, wantBody: "no report", wantRaw: "id: mine\n"},
		{name: "engine failure is reported", body: "id: mine\n", fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed", wantRaw: "id: mine\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodPost, "/providers/descriptors", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantRaw, string(tt.fake.uploaded))
		})
	}
}
