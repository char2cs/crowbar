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

type put struct {
	key  string
	body string
}

func requireAllOK(
	t *testing.T,
	engine *gin.Engine,
	method string,
	requests []put,
) {
	t.Helper()
	for _, request := range requests {
		require.Equal(t, http.StatusOK, serve(t, engine, method, "/settings/"+request.key, request.body).Code)
	}
}

func TestListWithoutASpaceNamesEveryStoredSpace(t *testing.T) {
	tests := []struct {
		name  string
		puts  []put
		reset []put
		want  string
	}{
		{
			name: "a per-Space key stored nowhere is left out",
			want: `[{"key":"core.fontSize","value":"14"},{"key":"core.theme","value":"dark"},{"key":"ext.compact","extension":"ext","section":"Ext","title":"Compact","description":"Denser","type":"boolean","default":false,"scope":"global","value":"false"}]`,
		},
		{
			name: "each stored Space is listed once, a reset one with its default",
			puts: []put{
				{key: "core.wrap", body: `{"value":"true","space":"space-2"}`},
				{key: "core.wrap", body: `{"value":"true","space":"space-1"}`},
				{key: "ext.tabWidth", body: `{"value":"8","space":"space-1"}`},
				{key: "ext.tabWidth", body: `{"value":"8","space":"space-2"}`},
			},
			reset: []put{{key: "ext.tabWidth?space=space-2"}},
			want:  `[{"key":"core.fontSize","value":"14"},{"key":"core.theme","value":"dark"},{"key":"core.wrap","space":"space-1","value":"true"},{"key":"core.wrap","space":"space-2","value":"true"},{"key":"ext.compact","extension":"ext","section":"Ext","title":"Compact","description":"Denser","type":"boolean","default":false,"scope":"global","value":"false"},{"key":"ext.tabWidth","extension":"ext","type":"number","default":4,"scope":"space","space":"space-1","value":"8"},{"key":"ext.tabWidth","extension":"ext","type":"number","default":4,"scope":"space","space":"space-2","value":"4"}]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			engine := newEngine(t)
			requireAllOK(t, engine, http.MethodPut, tc.puts)
			requireAllOK(t, engine, http.MethodDelete, tc.reset)

			rec := serve(t, engine, http.MethodGet, "/settings", "")

			require.Equal(t, http.StatusOK, rec.Code)
			require.JSONEq(t, `{"success":true,"data":`+tc.want+`}`, rec.Body.String())
		})
	}
}

func TestOnePerSpaceKeyStillNeedsASpace(t *testing.T) {
	tests := []struct {
		name   string
		method string
		body   string
	}{
		{name: "read", method: http.MethodGet},
		{name: "write", method: http.MethodPut, body: `{"value":"8"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := serve(t, newEngine(t), tc.method, "/settings/ext.tabWidth", tc.body)

			require.Equal(t, http.StatusBadRequest, rec.Code)
		})
	}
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
