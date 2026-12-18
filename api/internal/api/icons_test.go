package api_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pngSignature() []byte {
	return []byte("\x89PNG\r\n\x1a\n")
}

func storedIconPath(home string) string {
	return filepath.Join(home, "projects", "s1", "icon")
}

func jsonRequest(
	t *testing.T,
	method string,
	path string,
	payload any,
) *http.Request {
	t.Helper()
	raw, err := json.Marshal(payload)
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", gin.MIMEJSON)
	return req
}

func TestIcons_Upload(t *testing.T) {
	tests := []struct {
		name       string
		content    []byte
		wantStatus int
		wantStored bool
	}{
		{name: "an image is stored", content: pngSignature(), wantStatus: http.StatusNoContent, wantStored: true},
		{name: "text is refused", content: []byte("not an image"), wantStatus: http.StatusBadRequest, wantStored: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			f := newFixtureAt(t, nil, home)
			source := filepath.Join(t.TempDir(), "upload")
			require.NoError(t, os.WriteFile(source, tt.content, 0o600))
			rec := httptest.NewRecorder()

			f.handler.ServeHTTP(rec, jsonRequest(t, http.MethodPut, "/v1/spaces/s1/icon", map[string]string{"path": source}))

			assert.Equal(t, tt.wantStatus, rec.Code)
			images, _ := f.icons.stored()
			assert.Equal(t, tt.wantStored, len(images) == 1)
			_, err := os.Stat(storedIconPath(home))
			assert.Equal(t, tt.wantStored, err == nil)
		})
	}
}

func TestIcons_Emoji(t *testing.T) {
	tests := []struct {
		name       string
		emoji      string
		wantStatus int
		wantStored bool
	}{
		{name: "a single emoji", emoji: "🙂", wantStatus: http.StatusNoContent, wantStored: true},
		{name: "letters are refused", emoji: "ab", wantStatus: http.StatusBadRequest, wantStored: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t, nil)
			rec := httptest.NewRecorder()

			f.handler.ServeHTTP(rec, jsonRequest(t, http.MethodPut, "/v1/spaces/s1/icon/emoji", map[string]string{"emoji": tt.emoji}))

			assert.Equal(t, tt.wantStatus, rec.Code)
			_, emojis := f.icons.stored()
			assert.Equal(t, tt.wantStored, len(emojis) == 1)
		})
	}
}

func TestIcons_ServeAndRemove(t *testing.T) {
	home := t.TempDir()
	f := newFixtureAt(t, nil, home)
	require.NoError(t, os.MkdirAll(filepath.Dir(storedIconPath(home)), 0o700))
	require.NoError(t, os.WriteFile(storedIconPath(home), pngSignature(), 0o600))

	tests := []struct {
		name       string
		method     string
		wantStatus int
		wantOnDisk bool
	}{
		{name: "the stored icon is served", method: http.MethodGet, wantStatus: http.StatusOK, wantOnDisk: true},
		{name: "deleting removes the file", method: http.MethodDelete, wantStatus: http.StatusNoContent, wantOnDisk: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), tt.method, "/v1/spaces/s1/icon", nil)

			f.handler.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			_, err := os.Stat(storedIconPath(home))
			assert.Equal(t, tt.wantOnDisk, err == nil)
		})
	}
}
