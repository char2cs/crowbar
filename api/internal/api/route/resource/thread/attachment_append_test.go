package thread_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppendUpload(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		err        error
		wantStatus int
		wantBody   string
		wantChunk  string
		wantOffset int64
	}{
		{"passes the offset and body through", "?offset=3", nil, http.StatusOK, `"received":8`, "chunk", 3},
		{"refuses a missing offset", "", nil, http.StatusBadRequest, "offset required", "", 0},
		{"refuses a negative offset", "?offset=-1", nil, http.StatusBadRequest, "offset required", "", 0},
		{"refuses a non numeric offset", "?offset=abc", nil, http.StatusBadRequest, "offset required", "", 0},
		{"reports a usecase failure", "?offset=0", errors.New("conflict"), http.StatusInternalServerError, "internal", "chunk", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uploads := &fakeUploads{err: tt.err}
			engine := attachmentEngine(t, &fakeAttachments{}, uploads)

			rec := serveAs(t, engine, http.MethodPut, "/"+threadID+"/attachments/uploads/"+uploadID+tt.query,
				"application/octet-stream", strings.NewReader("chunk"))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.wantBody)
			require.Equal(t, tt.wantChunk, uploads.chunk)
			require.Equal(t, tt.wantOffset, uploads.offset)
		})
	}
}
