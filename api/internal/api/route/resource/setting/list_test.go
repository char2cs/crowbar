package setting_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/setting"
	"github.com/char2cs/crowbar/api/internal/app/usecase/setting/reading"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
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

func TestExtensionSettingViewsOf(t *testing.T) {
	tests := []struct {
		name    string
		entries []reading.ExtensionEntry
		want    string
	}{
		{"empty", nil, `[]`},
		{
			"declaration fields beside the value, in the given order",
			[]reading.ExtensionEntry{
				{
					Extension: "git",
					Setting:   registry.Setting{Key: "git.tab", Section: "View", Title: "Tab", Description: "Width", Type: "number", Default: 4.0, Scope: "space"},
					Value:     domainsetting.Value{Key: "git.tab", Space: "s1", Raw: "8"},
				},
				{
					Extension: "git",
					Setting:   registry.Setting{Key: "git.compact", Type: "boolean", Default: false, Scope: "global"},
					Value:     domainsetting.Value{Key: "git.compact", Raw: "false"},
				},
			},
			`[{"key":"git.tab","extension":"git","section":"View","title":"Tab","description":"Width","type":"number","default":4,"scope":"space","space":"s1","value":"8"},{"key":"git.compact","extension":"git","type":"boolean","default":false,"scope":"global","value":"false"}]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			engine := gin.New()
			setting.Register(engine.Group("/v1"), entryReader{entries: tc.entries}, nil)

			rec := serve(t, engine, "GET", "/settings", "")

			require.Equal(t, http.StatusOK, rec.Code)
			require.JSONEq(t, `{"success":true,"data":`+tc.want+`}`, rec.Body.String())
		})
	}
}

type entryReader struct {
	reading.Reader
	entries []reading.ExtensionEntry
}

func (r entryReader) ListCore(
	context.Context,
	string,
) (
	[]domainsetting.Value,
	error,
) {
	return nil, nil
}

func (r entryReader) ListInstalled(
	context.Context,
	string,
) (
	[]reading.ExtensionEntry,
	error,
) {
	return r.entries, nil
}
