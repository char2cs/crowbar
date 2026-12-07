package setting_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type resetCase struct {
	name       string
	path       string
	wantStatus int
	wantBody   string
}

func TestResetAnswers(t *testing.T) {
	tests := []resetCase{
		{name: "global key returns its default", path: "/settings/core.theme", wantStatus: http.StatusOK, wantBody: `"value":"dark"`},
		{name: "space key returns its default for the Space", path: "/settings/core.wrap?space=space-1", wantStatus: http.StatusOK, wantBody: `"value":"false"`},
		{name: "space key without a Space is invalid", path: "/settings/core.wrap", wantStatus: http.StatusBadRequest, wantBody: "per Space"},
		{name: "key outside the registry is not found", path: "/settings/core.missing", wantStatus: http.StatusNotFound, wantBody: "not declared"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t), http.MethodDelete, tt.path, "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestResetRestoresTheDefaultAfterAPut(t *testing.T) {
	engine := newEngine(t)

	serve(t, engine, http.MethodPut, "/settings/core.theme", `{"value":"light"}`)
	reset := serve(t, engine, http.MethodDelete, "/settings/core.theme", "")

	require.Contains(t, reset.Body.String(), `"value":"dark"`)
}
