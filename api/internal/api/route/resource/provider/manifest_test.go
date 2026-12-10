package provider_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type manifestCase struct {
	name        string
	method      string
	body        string
	fake        *fakeEngine
	wantStatus  int
	wantBody    string
	wantEnabled bool
}

func TestManifestReadsAndSwitches(t *testing.T) {
	tests := []manifestCase{
		{name: "get serves the switch", method: http.MethodGet, fake: &fakeEngine{manifest: true}, wantStatus: http.StatusOK, wantBody: `"enabled":true`, wantEnabled: true},
		{name: "get failure is reported", method: http.MethodGet, fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed"},
		{name: "put true enables", method: http.MethodPut, body: `{"enabled":true}`, fake: &fakeEngine{}, wantStatus: http.StatusOK, wantBody: `"enabled":true`, wantEnabled: true},
		{name: "put false disables", method: http.MethodPut, body: `{"enabled":false}`, fake: &fakeEngine{manifest: true}, wantStatus: http.StatusOK, wantBody: `"enabled":false`},
		{name: "put malformed body is refused", method: http.MethodPut, body: `{`, fake: &fakeEngine{}, wantStatus: http.StatusBadRequest},
		{name: "put failure is reported", method: http.MethodPut, body: `{"enabled":true}`, fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed", wantEnabled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), tt.method, "/providers/model-manifest-fetch", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantEnabled, tt.fake.manifest)
		})
	}
}
