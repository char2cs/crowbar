package chunk_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBeginUpload(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		received     int64
		err          error
		wantStatus   int
		wantReceived string
	}{
		{"answers the bytes already held", `{"id":"a1","fileName":"f.bin","size":9}`, 4, nil, http.StatusOK, `"received":4`},
		{"refuses a body without a file name", `{"id":"a1"}`, 0, nil, http.StatusBadRequest, "fileName"},
		{"refuses a body without an id", `{"fileName":"f.bin"}`, 0, nil, http.StatusBadRequest, "id"},
		{"refuses malformed json", `{`, 0, nil, http.StatusBadRequest, "required"},
		{"reports a usecase failure", `{"id":"a1","fileName":"f.bin"}`, 0, errors.New("disk"), http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uploads := &fakeUploads{received: tt.received, err: tt.err}
			engine := attachmentEngine(t, &fakeAttachments{}, uploads)

			rec := serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments/uploads", "application/json", strings.NewReader(tt.body))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.wantReceived)
		})
	}
}

func TestBeginUploadPassesTheRequestThrough(t *testing.T) {
	uploads := &fakeUploads{}
	engine := attachmentEngine(t, &fakeAttachments{}, uploads)

	serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments/uploads", "application/json",
		strings.NewReader(`{"id":"a1","fileName":"f.bin","size":9}`))

	require.Equal(t, [4]string{threadID, "a1", "f.bin", ""}, uploads.began)
	require.EqualValues(t, 9, uploads.beganSize)
}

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
