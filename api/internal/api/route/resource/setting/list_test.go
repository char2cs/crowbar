package setting_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

type listCase struct {
	name       string
	path       string
	wantStatus int
	wantBody   string
}

func TestListAnswers(t *testing.T) {
	tests := []listCase{
		{
			name:       "core keys sort by key, then each extension declares its settings in order",
			path:       "/settings",
			wantStatus: http.StatusOK,
			wantBody:   `[{"key":"core.fontSize","value":"14"},{"key":"core.theme","value":"dark"},{"key":"core.wrap","space":"space-1","value":"false"},{"key":"ext.compact","extension":"ext","section":"Ext","title":"Compact","description":"Denser","type":"boolean","default":false,"scope":"global","value":"false"},{"key":"ext.tabWidth","extension":"ext","type":"number","default":4,"scope":"space","space":"space-1","value":"4"}]`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t), "GET", tt.path+"?space=space-1", "")
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestListWithoutASpaceIsInvalidWhenAKeyIsPerSpace(t *testing.T) {
	rec := serve(t, newEngine(t), "GET", "/settings", "")

	require.Equal(t, http.StatusBadRequest, rec.Code)
	require.Contains(t, rec.Body.String(), "per Space")
}
