package thread_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAbortUpload(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"answers no content", nil, http.StatusNoContent},
		{"reports a usecase failure", errors.New("disk"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attachments := &fakeAttachments{err: tt.err}
			engine := attachmentEngine(t, attachments, &fakeUploads{})

			rec := serveAs(t, engine, http.MethodDelete, "/"+threadID+"/attachments/uploads/"+uploadID,
				"application/json", strings.NewReader(""))

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, [2]string{threadID, uploadID}, attachments.aborted)
		})
	}
}
