package icon_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/route/system/icon"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name       string
		data       []byte
		wantOK     bool
		wantStatus int
		wantBody   string
	}{
		{name: "image passes", data: pngBytes(), wantOK: true, wantStatus: http.StatusOK},
		{name: "text is refused", data: []byte("hello"), wantStatus: http.StatusBadRequest, wantBody: "icon must be an image file"},
		{name: "oversize is refused", data: make([]byte, icon.MaxBytes+1), wantStatus: http.StatusBadRequest, wantBody: "icon must be under 2 MB"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, rec := newContext(httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", nil))

			require.Equal(t, tt.wantOK, icon.Validate(c, tt.data))
			require.Equal(t, tt.wantStatus, rec.Code)
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}
