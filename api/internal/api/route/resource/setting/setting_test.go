package setting_test

import (
	"cmp"
	"context"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/resource/setting"
	usecase "github.com/char2cs/crowbar/api/internal/app/usecase/setting"
	domainsetting "github.com/char2cs/crowbar/api/internal/domain/setting"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type storeKey struct {
	key   domainsetting.Key
	space string
}

type fakeStore struct {
	values map[storeKey]domainsetting.Value
}

func (f *fakeStore) ListByPrefix(
	_ context.Context,
	id extension.ID,
) (
	held []domainsetting.Value,
	err error,
) {
	for _, value := range f.values {
		if value.Key.Prefix() == id.String() {
			held = append(held, value)
		}
	}
	slices.SortFunc(held, func(
		a domainsetting.Value,
		b domainsetting.Value,
	) int {
		return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.Space, b.Space))
	})
	return held, nil
}

func (f *fakeStore) Get(
	_ context.Context,
	key domainsetting.Key,
	space string,
) (
	*domainsetting.Value,
	error,
) {
	value, ok := f.values[storeKey{key: key, space: space}]
	if !ok {
		return nil, nil
	}
	return &value, nil
}

func (f *fakeStore) Set(
	_ context.Context,
	value domainsetting.Value,
) error {
	f.values[storeKey{key: value.Key, space: value.Space}] = value
	return nil
}

func (f *fakeStore) Delete(
	_ context.Context,
	key domainsetting.Key,
) error {
	delete(f.values, storeKey{key: key})
	return nil
}

type fakeDeclarations map[extension.ID][]registry.Setting

func (f fakeDeclarations) Installed() []extension.ID {
	return slices.Sorted(maps.Keys(f))
}

func (f fakeDeclarations) Settings(
	id extension.ID,
) []registry.Setting {
	return f[id]
}

func newEngine(
	t *testing.T,
) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	declarations := fakeDeclarations{
		"ext": {
			{Key: "ext.compact", Section: "Ext", Title: "Compact", Description: "Denser", Type: "boolean", Default: false, Scope: "global"},
			{Key: "ext.tabWidth", Type: "number", Default: 4.0, Scope: "space"},
		},
	}
	reader, writer, err := usecase.New(
		&fakeStore{values: map[storeKey]domainsetting.Value{}},
		declarations,
		declarations,
		[]usecase.Definition{
			{Key: "core.theme", Type: domainsetting.TypeString, Scope: domainsetting.ScopeGlobal, Default: "dark"},
			{Key: "core.fontSize", Type: domainsetting.TypeNumber, Scope: domainsetting.ScopeGlobal, Default: 14},
			{Key: "core.wrap", Type: domainsetting.TypeBoolean, Scope: domainsetting.ScopeSpace, Default: false},
		},
	)
	require.NoError(t, err)
	engine := gin.New()
	setting.Register(engine.Group("/v1"), reader, writer)
	return engine
}

func serve(
	t *testing.T,
	engine *gin.Engine,
	method string,
	path string,
	body string,
) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "/v1"+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

type routeCase struct {
	name       string
	method     string
	path       string
	body       string
	wantStatus int
}

func TestRegisterMountsSettingRoutes(t *testing.T) {
	tests := []routeCase{
		{name: "list is served", method: http.MethodGet, path: "/settings?space=space-1", wantStatus: http.StatusOK},
		{name: "get is served", method: http.MethodGet, path: "/settings/core.theme", wantStatus: http.StatusOK},
		{name: "put is served", method: http.MethodPut, path: "/settings/core.theme", body: `{"value":"light"}`, wantStatus: http.StatusOK},
		{name: "delete is served", method: http.MethodDelete, path: "/settings/core.theme", wantStatus: http.StatusOK},
		{name: "post is not served", method: http.MethodPost, path: "/settings/core.theme", wantStatus: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t), tt.method, tt.path, tt.body)
			require.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}
