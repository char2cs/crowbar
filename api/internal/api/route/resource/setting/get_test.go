package setting_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type getCase struct {
	name       string
	path       string
	wantStatus int
	wantBody   string
}

func TestGetAnswers(t *testing.T) {
	tests := []getCase{
		{name: "global key reads its default", path: "/settings/core.theme", wantStatus: http.StatusOK, wantBody: `"value":"dark"`},
		{name: "extension key reads its declared default", path: "/settings/ext.compact", wantStatus: http.StatusOK, wantBody: `"key":"ext.compact","value":"false"`},
		{name: "space key reads for the named Space", path: "/settings/core.wrap?space=space-1", wantStatus: http.StatusOK, wantBody: `"space":"space-1"`},
		{name: "space key without a Space is invalid", path: "/settings/core.wrap", wantStatus: http.StatusBadRequest, wantBody: "per Space"},
		{name: "global key with a Space is invalid", path: "/settings/core.theme?space=space-1", wantStatus: http.StatusBadRequest, wantBody: "global"},
		{name: "key outside the registry is not found", path: "/settings/core.missing", wantStatus: http.StatusNotFound, wantBody: "not declared"},
		{name: "malformed key is invalid", path: "/settings/nodot", wantStatus: http.StatusBadRequest, wantBody: "must be"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t), http.MethodGet, tt.path, "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
