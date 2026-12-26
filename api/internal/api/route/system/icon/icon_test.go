package icon_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

func pngBytes() []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
}

func newContext(
	req *http.Request,
) (
	*gin.Context,
	*httptest.ResponseRecorder,
) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = req
	return c, rec
}

func fixturePath(
	t *testing.T,
	data []byte,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "icon")
	if data != nil {
		require.NoError(t, os.WriteFile(path, data, 0o600))
	}
	return path
}

func TestServe(t *testing.T) {
	tests := []struct {
		name         string
		data         []byte
		wantStatus   int
		wantBody     []byte
		wantCacheCtl string
	}{
		{name: "missing file is not found", wantStatus: http.StatusNotFound},
		{name: "oversize file is not found", data: make([]byte, icon.MaxBytes+1), wantStatus: http.StatusNotFound},
		{name: "icon bytes are sent", data: pngBytes(), wantStatus: http.StatusOK, wantBody: pngBytes(), wantCacheCtl: "no-cache"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := fixturePath(t, tt.data)
			c, rec := newContext(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

			icon.Serve(c, path)

			require.Equal(t, tt.wantStatus, c.Writer.Status())
			require.True(t, bytes.Equal(tt.wantBody, rec.Body.Bytes()))
			require.Equal(t, tt.wantCacheCtl, rec.Header().Get("Cache-Control"))
		})
	}
}
