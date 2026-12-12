package folder_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestIconAnswers(t *testing.T) {
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 16)...)
	tests := []struct {
		name        string
		fake        *fakeEngine
		wantStatus  int
		wantType    string
		wantCache   string
		wantIconFor string
	}{
		{
			name:        "image is served with the icon headers",
			fake:        &fakeEngine{image: png},
			wantStatus:  http.StatusOK,
			wantType:    "image/png",
			wantCache:   "no-cache",
			wantIconFor: "s1/f1",
		},
		{
			name:        "folder without an image is not found",
			fake:        &fakeEngine{iconErr: problem.ErrNotFound},
			wantStatus:  http.StatusNotFound,
			wantIconFor: "s1/f1",
		},
		{
			name:        "engine failure is reported",
			fake:        &fakeEngine{iconErr: errors.New("engine failed")},
			wantStatus:  http.StatusInternalServerError,
			wantIconFor: "s1/f1",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(t, newEngine(t, tt.fake), http.MethodGet, "/spaces/s1/folders/f1/icon", "")

			require.Equal(t, tt.wantStatus, rec.Code)
			assert.Equal(t, tt.wantIconFor, tt.fake.iconFor)
			assert.Equal(t, tt.wantCache, rec.Header().Get("Cache-Control"))
			requireImage(t, rec, tt.wantType, png)
		})
	}
}

func requireImage(
	t *testing.T,
	rec *httptest.ResponseRecorder,
	wantType string,
	image []byte,
) {
	t.Helper()
	if wantType == "" {
		return
	}
	assert.Equal(t, wantType, rec.Header().Get("Content-Type"))
	assert.Equal(t, image, rec.Body.Bytes())
}
