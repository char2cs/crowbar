package thread_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestBlob(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantType    string
		wantNoSniff string
	}{
		{"serves the bytes as inert text", nil, http.StatusOK, "text/plain; charset=utf-8", "nosniff"},
		{"malformed ref is invalid", problem.ErrInvalidArgument, http.StatusBadRequest, "application/json; charset=utf-8", ""},
		{"unknown ref is not found", problem.ErrNotFound, http.StatusNotFound, "application/json; charset=utf-8", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			artifacts := &fakeArtifacts{blob: []byte("tool output"), err: tt.err}
			engine := feedEngine(t, &fakeFeeds{}, artifacts, &fakeSlash{})

			rec := serve(t, engine, http.MethodGet, "/"+threadID+"/blobs/ref-1", "")

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantType, rec.Header().Get("Content-Type"))
			require.Equal(t, tt.wantNoSniff, rec.Header().Get("X-Content-Type-Options"))
		})
	}
}
