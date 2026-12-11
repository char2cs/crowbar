package attachment_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestUpload_StoresTheIDPrefixedSanitisedName(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"plain", "photo.png", "ab12-photo.png"},
		{"path traversal", "../../etc/passwd", "ab12-passwd"},
		{"spaces and parens", "my file (1).png", "ab12-my_file_1_.png"},
		{"brackets", "a[1] b.txt", "ab12-a_1_b.txt"},
		{"multiple dots", "a.b.c.tar.gz", "ab12-a.b.c.tar.gz"},
		{"only extension", ".gitignore", "ab12-.gitignore"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			stored, err := attachment.New(dirsIn(home)).Upload(threadID, uploadID, tc.in, []byte("x"))
			require.NoError(t, err)
			assert.Equal(t, tc.want, stored.FileName)
			assert.Equal(t, 1, stored.Size)
			assert.FileExists(t, filepath.Join(attachmentsDir(home), tc.want))
		})
	}
}

func TestUpload_Refuses(t *testing.T) {
	tests := []struct {
		name     string
		uploadID string
		fileName string
		data     []byte
		want     error
	}{
		{"invalid id", "../escape", "a.bin", []byte("x"), problem.ErrInvalidArgument},
		{"dot dot name", uploadID, "..", []byte("x"), problem.ErrInvalidArgument},
		{"separator name", uploadID, "/", []byte("x"), problem.ErrInvalidArgument},
		{"oversize", uploadID, "a.bin", make([]byte, attachment.MaxBytes+1), attachment.ErrTooLarge},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := attachment.New(dirsIn(t.TempDir())).Upload(threadID, tc.uploadID, tc.fileName, tc.data)
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestUpload_AcceptsExactlyMaxBytes(t *testing.T) {
	stored, err := attachment.New(dirsIn(t.TempDir())).Upload(threadID, uploadID, "a.bin", make([]byte, attachment.MaxBytes))
	require.NoError(t, err)
	assert.Equal(t, attachment.MaxBytes, stored.Size)
}

func TestUpload_SameUploadAgainReturnsTheStoredAttachment(t *testing.T) {
	svc := attachment.New(dirsIn(t.TempDir()))
	first, err := svc.Upload(threadID, uploadID, "photo.png", pngBytes())
	require.NoError(t, err)
	again, err := svc.Upload(threadID, uploadID, "photo.png", pngBytes())
	require.NoError(t, err)
	assert.Equal(t, first, again)
}

func TestUpload_NeverOverwritesAStoredAttachment(t *testing.T) {
	home := t.TempDir()
	svc := attachment.New(dirsIn(home))
	_, err := svc.Upload(threadID, uploadID, "a.bin", []byte("old"))
	require.NoError(t, err)
	_, err = svc.Upload(threadID, uploadID, "a.bin", []byte("longer"))
	require.ErrorIs(t, err, problem.ErrConflict)
	got, err := os.ReadFile(filepath.Join(attachmentsDir(home), "ab12-a.bin"))
	require.NoError(t, err)
	assert.Equal(t, "old", string(got))
}

func TestUpload_FailsWhenTheHomeIsNotWritable(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	home := t.TempDir()
	require.NoError(t, os.Chmod(home, 0o500))
	t.Cleanup(func() { require.NoError(t, os.Chmod(home, 0o700)) })
	_, err := attachment.New(dirsIn(home)).Upload(threadID, uploadID, "a.bin", []byte("x"))
	require.Error(t, err)
}

func TestGet(t *testing.T) {
	home := t.TempDir()
	svc := attachment.New(dirsIn(home))
	stored, err := svc.Upload(threadID, uploadID, "photo.png", pngBytes())
	require.NoError(t, err)
	oversize := filepath.Join(attachmentsDir(home), "big.bin")
	require.NoError(t, os.WriteFile(oversize, make([]byte, attachment.MaxBytes+1), 0o600))
	tests := []struct {
		name     string
		fileName string
		want     error
	}{
		{"missing", "nope.bin", attachment.ErrNotFound},
		{"empty", "", attachment.ErrNotFound},
		{"dot dot", "..", attachment.ErrNotFound},
		{"separator", "../x", attachment.ErrNotFound},
		{"slash", "/", attachment.ErrNotFound},
		{"too large", "big.bin", attachment.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := svc.Get(threadID, tc.fileName)
			require.ErrorIs(t, err, tc.want)
		})
	}
	data, contentType, err := svc.Get(threadID, stored.FileName)
	require.NoError(t, err)
	assert.Equal(t, pngBytes(), data)
	assert.Equal(t, "image/png", contentType)
}

func TestGet_UnknownThreadIsNotFound(t *testing.T) {
	_, _, err := attachment.New(dirsIn(t.TempDir())).Get("nothread", "a.bin")
	require.ErrorIs(t, err, attachment.ErrNotFound)
}

func TestUpload_NamesAnUnnamedUploadFromItsSniffedContent(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n0000")
	tests := []struct {
		name string
		data []byte
		want string
	}{
		{"png", png, `^ab12-pasted-image-\d{8}T\d{6}\.png$`},
		{"unknown content", []byte("plain"), `^ab12-pasted-image-\d{8}T\d{6}\.bin$`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stored, err := attachment.New(dirsIn(t.TempDir())).Upload(threadID, uploadID, "", tc.data)
			require.NoError(t, err)
			assert.Regexp(t, tc.want, stored.FileName)
		})
	}
}
