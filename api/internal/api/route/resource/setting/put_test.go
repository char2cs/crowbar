package setting_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type putCase struct {
	name       string
	path       string
	body       string
	wantStatus int
	wantBody   string
}

func TestPutAnswers(t *testing.T) {
	tests := []putCase{
		{name: "string value is stored", path: "/settings/core.theme", body: `{"value":"light"}`, wantStatus: http.StatusOK, wantBody: `"value":"light"`},
		{name: "number literal is stored", path: "/settings/core.fontSize", body: `{"value":16}`, wantStatus: http.StatusOK, wantBody: `"value":"16"`},
		{name: "boolean literal is stored for a Space", path: "/settings/core.wrap", body: `{"value":true,"space":"space-1"}`, wantStatus: http.StatusOK, wantBody: `"space":"space-1","value":"true"`},
		{name: "wrong type names the type", path: "/settings/core.fontSize", body: `{"value":"big"}`, wantStatus: http.StatusBadRequest, wantBody: "not a number"},
		{name: "wrong boolean names the type", path: "/settings/core.wrap", body: `{"value":"maybe","space":"space-1"}`, wantStatus: http.StatusBadRequest, wantBody: "not a boolean"},
		{name: "key outside the registry is refused", path: "/settings/core.missing", body: `{"value":"x"}`, wantStatus: http.StatusNotFound, wantBody: "not declared"},
		{name: "missing value is invalid", path: "/settings/core.theme", body: `{}`, wantStatus: http.StatusBadRequest, wantBody: "value is required"},
		{name: "malformed body is invalid", path: "/settings/core.theme", body: `{`, wantStatus: http.StatusBadRequest, wantBody: "must be {value, space?}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t), http.MethodPut, tt.path, tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestPutThenGetReturnsTheStoredValue(t *testing.T) {
	engine := newEngine(t)

	put := serve(t, engine, http.MethodPut, "/settings/core.theme", `{"value":"light"}`)
	got := serve(t, engine, http.MethodGet, "/settings/core.theme", "")

	require.Equal(t, http.StatusOK, put.Code)
	require.Contains(t, got.Body.String(), `"value":"light"`)
}
