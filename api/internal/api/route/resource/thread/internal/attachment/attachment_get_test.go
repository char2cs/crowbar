package attachment_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func TestGetAttachment(t *testing.T) {
	tests := []struct {
		name            string
		method          string
		contentType     string
		err             error
		wantStatus      int
		wantDisposition string
		wantCache       string
	}{
		{"serves an image inline", http.MethodGet, "image/png", nil, http.StatusOK, "inline", "no-cache"},
		{"serves a script as a sandboxed download", http.MethodGet, "text/html", nil, http.StatusOK, "attachment", "no-cache"},
		{"serves an svg as a download", http.MethodGet, "image/svg+xml", nil, http.StatusOK, "attachment", "no-cache"},
		{"answers head too", http.MethodHead, "image/png", nil, http.StatusOK, "inline", "no-cache"},
		{"missing file is not found", http.MethodGet, "", problem.ErrNotFound, http.StatusNotFound, "", ""},
		{"reports a usecase failure", http.MethodGet, "", errors.New("disk"), http.StatusInternalServerError, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attachments := &fakeAttachments{data: []byte("bytes"), contentType: tt.contentType, err: tt.err}
			engine := attachmentEngine(t, attachments, &fakeUploads{})

			rec := serveAs(t, engine, tt.method, "/"+threadID+"/attachments/f.png", "application/json", strings.NewReader(""))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantDisposition, rec.Header().Get("Content-Disposition"))
			require.Equal(t, tt.wantCache, rec.Header().Get("Cache-Control"))
		})
	}
}
