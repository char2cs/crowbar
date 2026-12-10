package provider_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type levelCase struct {
	name       string
	method     string
	body       string
	fake       *fakeEngine
	wantStatus int
	wantBody   string
	wantLevel  string
}

func TestLevelReadsAndWrites(t *testing.T) {
	tests := []levelCase{
		{name: "get serves the level", method: http.MethodGet, fake: &fakeEngine{level: "ask"}, wantStatus: http.StatusOK, wantBody: `"level":"ask"`, wantLevel: "ask"},
		{name: "get failure is reported", method: http.MethodGet, fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed"},
		{name: "put stores and echoes the level", method: http.MethodPut, body: `{"level":"auto"}`, fake: &fakeEngine{}, wantStatus: http.StatusOK, wantBody: `"level":"auto"`, wantLevel: "auto"},
		{name: "put malformed body is refused", method: http.MethodPut, body: `{`, fake: &fakeEngine{}, wantStatus: http.StatusBadRequest},
		{name: "put failure is reported", method: http.MethodPut, body: `{"level":"auto"}`, fake: &fakeEngine{err: errEngine}, wantStatus: http.StatusInternalServerError, wantBody: "engine failed", wantLevel: "auto"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), tt.method, "/providers/permission-level", tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantLevel, tt.fake.level)
		})
	}
}
