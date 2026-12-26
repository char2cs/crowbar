package system_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/system"
	"github.com/char2cs/crowbar/api/internal/core/perf"
)

type browseEnvelope struct {
	Success bool                 `json:"success"`
	Data    []system.BrowseEntry `json:"data"`
}

func browseRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	system.Register(r.Group("/"), perf.New())
	return r
}

func browse(
	t *testing.T,
	target string,
) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	browseRouter().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
	return rec
}

func TestBrowse_ListsDirectoriesFirstThenByName(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(dir, "zeta"), 0o750))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "alpha"), 0o750))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("x"), 0o600))

	rec := browse(t, "/system/browse?path="+url.QueryEscape(dir))

	require.Equal(t, http.StatusOK, rec.Code)
	var body browseEnvelope
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	names := make([]string, 0, len(body.Data))
	for _, e := range body.Data {
		names = append(names, e.Name)
	}
	assert.Equal(t, []string{"alpha", "zeta", "readme.txt"}, names)
	assert.Equal(t, filepath.Join(dir, "alpha"), body.Data[0].Path)
	assert.True(t, body.Data[0].IsDir)
	assert.False(t, body.Data[2].IsDir)
}

func TestBrowse_RootChildPathsAreJoined(t *testing.T) {
	root := filepath.VolumeName(t.TempDir()) + string(filepath.Separator)

	rec := browse(t, "/system/browse?path="+url.QueryEscape(root))

	require.Equal(t, http.StatusOK, rec.Code)
	var body browseEnvelope
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	require.NotEmpty(t, body.Data)
	for _, e := range body.Data {
		assert.Equal(t, filepath.Join(root, e.Name), e.Path)
	}
}

func TestBrowse_RefusesUnreadablePaths(t *testing.T) {
	file := filepath.Join(t.TempDir(), "notadir.txt")
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))

	tests := []struct {
		name   string
		target string
		want   int
	}{
		{name: "relative path", target: "/system/browse?path=.", want: http.StatusBadRequest},
		{name: "nonexistent path", target: "/system/browse?path=/definitely/not/a/real/path/xyz", want: http.StatusBadRequest},
		{name: "file path", target: "/system/browse?path=" + url.QueryEscape(file), want: http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, browse(t, tt.target).Code)
		})
	}
}

func TestBrowse_EmptyPathDefaultsToHome(t *testing.T) {
	assert.Equal(t, http.StatusOK, browse(t, "/system/browse").Code)
}
