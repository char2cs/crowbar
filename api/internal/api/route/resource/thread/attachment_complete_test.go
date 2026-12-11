package thread_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCompleteUpload(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		err        error
		wantStatus int
		wantBody   string
	}{
		{"answers the stored record with 201", `{"fileName":"f.bin","size":9}`, nil, http.StatusCreated, `"fileName":"f.bin"`},
		{"refuses a body without a file name", `{"size":9}`, nil, http.StatusBadRequest, "fileName required"},
		{"refuses malformed json", `{`, nil, http.StatusBadRequest, "fileName required"},
		{"reports a usecase failure", `{"fileName":"f.bin"}`, errors.New("disk"), http.StatusInternalServerError, "internal"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			uploads := &fakeUploads{err: tt.err}
			engine := attachmentEngine(t, &fakeAttachments{}, uploads)

			rec := serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments/uploads/"+uploadID+"/complete",
				"application/json", strings.NewReader(tt.body))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Contains(t, rec.Body.String(), tt.wantBody)
		})
	}
}

func TestCompleteUploadPassesTheRequestThrough(t *testing.T) {
	uploads := &fakeUploads{}
	engine := attachmentEngine(t, &fakeAttachments{}, uploads)

	serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments/uploads/"+uploadID+"/complete",
		"application/json", strings.NewReader(`{"fileName":"f.bin","size":9}`))

	require.Equal(t, [3]string{threadID, uploadID, "f.bin"}, uploads.completed)
	require.EqualValues(t, 9, uploads.size)
}
