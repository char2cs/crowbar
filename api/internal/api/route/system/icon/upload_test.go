package icon_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

func jsonRequest(
	t *testing.T,
	body string,
) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func multipartRequest(
	t *testing.T,
	field string,
	data []byte,
) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(field, "icon.png")
	require.NoError(t, err)
	_, err = part.Write(data)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func TestReadUpload(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "icon.png")
	require.NoError(t, os.WriteFile(valid, pngBytes(), 0o600))
	oversize := filepath.Join(dir, "big.png")
	require.NoError(t, os.WriteFile(oversize, make([]byte, icon.MaxBytes+1), 0o600))
	tests := []struct {
		name       string
		req        *http.Request
		wantOK     bool
		wantData   []byte
		wantStatus int
		wantBody   string
	}{
		{name: "json path reads the file", req: jsonRequest(t, `{"path":"`+valid+`"}`), wantOK: true, wantData: pngBytes(), wantStatus: http.StatusOK},
		{name: "json without path is refused", req: jsonRequest(t, `{}`), wantStatus: http.StatusBadRequest, wantBody: "icon path required"},
		{name: "json missing file is refused", req: jsonRequest(t, `{"path":"`+filepath.Join(dir, "nope")+`"}`), wantStatus: http.StatusBadRequest, wantBody: "could not read icon file"},
		{name: "json oversize file is refused", req: jsonRequest(t, `{"path":"`+oversize+`"}`), wantStatus: http.StatusBadRequest, wantBody: "icon must be under 2 MB"},
		{name: "multipart icon field is read", req: multipartRequest(t, "icon", pngBytes()), wantOK: true, wantData: pngBytes(), wantStatus: http.StatusOK},
		{name: "multipart without icon field is refused", req: multipartRequest(t, "other", pngBytes()), wantStatus: http.StatusBadRequest, wantBody: "icon field required"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rec := newContext(tt.req)

			data, ok := icon.ReadUpload(c)

			require.Equal(t, tt.wantOK, ok)
			require.Equal(t, tt.wantData, data)
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
