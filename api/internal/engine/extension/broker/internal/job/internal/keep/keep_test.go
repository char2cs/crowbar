package keep_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/job/internal/keep"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/work"
)

const (
	owner = extension.ID("ext-a")
	limit = 8
	all   = 1 << 20
)

func shelved(t *testing.T) keep.Shelf {
	t.Helper()
	shelf, err := keep.New(filepath.Join(t.TempDir(), "kept"), limit)
	require.NoError(t, err)
	return shelf
}

func opened(
	t *testing.T,
	shelf keep.Shelf,
	key string,
) keep.Kept {
	t.Helper()
	kept, err := shelf.Open(owner, key)
	require.NoError(t, err)
	return kept
}

func content(
	t *testing.T,
	shelf keep.Shelf,
	key string,
	which work.Which,
) (
	text string,
) {
	t.Helper()
	data, _, err := shelf.Read(owner, key, which, 0, all)
	require.NoError(t, err)
	return string(data)
}

func TestNew_RefusesADirectoryItCannotMake(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	_, err := keep.New(filepath.Join(file, "kept"), limit)

	assert.Error(t, err)
}
