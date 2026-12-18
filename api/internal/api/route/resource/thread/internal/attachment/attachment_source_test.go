package attachment_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestUploadFromHostPath(t *testing.T) {
	dir := t.TempDir()
	small := filepath.Join(dir, "shot.png")
	require.NoError(t, os.WriteFile(small, []byte("pixels"), 0o600))
	huge := filepath.Join(dir, "huge.bin")
	require.NoError(t, os.WriteFile(huge, nil, 0o600))
	require.NoError(t, os.Truncate(huge, maxAttachmentBytes+1))
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantName   string
	}{
		{"reads the host file", `{"path":"` + small + `","id":"a1"}`, http.StatusCreated, "shot.png"},
		{"requires a path", `{"id":"a1"}`, http.StatusBadRequest, ""},
		{"requires an id", `{"path":"` + small + `"}`, http.StatusBadRequest, ""},
		{"refuses malformed json", `{`, http.StatusBadRequest, ""},
		{"missing file is 400", `{"path":"` + filepath.Join(dir, "none") + `","id":"a1"}`, http.StatusBadRequest, ""},
		{"directory is 400", `{"path":"` + dir + `","id":"a1"}`, http.StatusBadRequest, ""},
		{"oversized file is 413", `{"path":"` + huge + `","id":"a1"}`, http.StatusRequestEntityTooLarge, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attachments := &fakeAttachments{}
			engine := attachmentEngine(t, attachments, &fakeUploads{})

			rec := serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments", "application/json", strings.NewReader(tt.body))

			require.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
			require.Equal(t, tt.wantName, attachments.uploaded.Name)
		})
	}
}

func TestUploadFromPathThatGrowsPastCapBetweenStatAndRead(t *testing.T) {
	fifo := filepath.Join(t.TempDir(), "growing")
	require.NoError(t, syscall.Mkfifo(fifo, 0o600))
	var writers sync.WaitGroup
	writers.Go(func() {
		writer, err := os.OpenFile(fifo, os.O_WRONLY, 0)
		if err != nil {
			return
		}
		defer func() { _ = writer.Close() }()
		_, _ = writer.Write(make([]byte, maxAttachmentBytes+2))
	})
	t.Cleanup(writers.Wait)
	attachments := &fakeAttachments{}
	engine := attachmentEngine(t, attachments, &fakeUploads{})

	rec := serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments", "application/json",
		strings.NewReader(`{"path":"`+fifo+`","id":"ab12"}`))

	require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
	require.Empty(t, attachments.uploaded.ID)
}

func TestUploadFromUnreadablePath(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	locked := filepath.Join(t.TempDir(), "locked.bin")
	require.NoError(t, os.WriteFile(locked, []byte("x"), 0o000))
	attachments := &fakeAttachments{}
	engine := attachmentEngine(t, attachments, &fakeUploads{})

	rec := serveAs(t, engine, http.MethodPost, "/"+threadID+"/attachments", "application/json",
		strings.NewReader(`{"path":"`+locked+`","id":"a1"}`))

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	require.Empty(t, attachments.uploaded.ID)
}
