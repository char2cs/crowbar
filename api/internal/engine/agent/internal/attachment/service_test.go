package attachment_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/attachment"
)

func TestNew_RolesShareOneStore(t *testing.T) {
	svc := attachment.New(dirsIn(t.TempDir()))

	stored, err := svc.Upload(threadID, uploadID, "a.bin", []byte("x"))
	require.NoError(t, err)
	data, _, err := svc.Get(threadID, stored.FileName)

	require.NoError(t, err)
	assert.Equal(t, []byte("x"), data)
}
