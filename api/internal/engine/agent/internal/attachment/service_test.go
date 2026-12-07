package attachment_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
)

const (
	threadID = "t1"
	uploadID = "ab12"
)

func pngBytes() []byte {
	return append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 32)...)
}

func attachmentsDir(
	home string,
) string {
	return filepath.Join(home, "threads", threadID, "attachments")
}

func dirsIn(
	home string,
) func(string) string {
	return func(id string) string {
		return filepath.Join(home, "threads", id, "attachments")
	}
}

func partPathFor(
	home string,
	id string,
) string {
	return filepath.Join(attachmentsDir(home), ".uploads", id+".part")
}

func partPath(
	home string,
) string {
	return partPathFor(home, uploadID)
}

func TestService_RefusesAThreadIDThatIsNotAPlainID(t *testing.T) {
	svc := attachment.New(dirsIn(t.TempDir()))
	tests := []struct {
		name string
		call func() error
		want error
	}{
		{"begin", func() error {
			_, err := svc.Begin("../escape", uploadID, "a.bin", 1)
			return err
		}, problem.ErrInvalidArgument},
		{"upload", func() error {
			_, err := svc.Upload("../escape", uploadID, "a.bin", []byte("x"))
			return err
		}, problem.ErrInvalidArgument},
		{"append", func() error {
			_, err := svc.Append("../escape", uploadID, 0, bytes.NewReader(nil))
			return err
		}, attachment.ErrNotFound},
		{"complete", func() error {
			_, err := svc.Complete("../escape", uploadID, "a.bin", 1)
			return err
		}, attachment.ErrNotFound},
		{"get", func() error {
			_, _, err := svc.Get("../escape", "a.bin")
			return err
		}, attachment.ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ErrorIs(t, tc.call(), tc.want)
		})
	}
}

func TestService_StoresUnderTheThreadAndNotInAnyWorkspace(t *testing.T) {
	home := t.TempDir()
	stored, err := attachment.New(dirsIn(home)).Upload(threadID, uploadID, "a.bin", []byte("x"))
	require.NoError(t, err)
	assert.Equal(t, "threads/t1/attachments/ab12-a.bin", stored.Ref)
	assert.FileExists(t, filepath.Join(attachmentsDir(home), "ab12-a.bin"))
}
