package access_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/repository/folder/internal/access"
)

func TestRow_AFileWhereTheDirectoryWasSaysGone(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-directory")
	require.NoError(t, os.WriteFile(file, nil, 0o600))
	folders := Seeded(t, Roots{Space: file}).Access.Folders

	_, err := folders.RowPlace(context.Background(), Loose)

	require.ErrorIs(t, err, access.ErrDirectoryGone)
}
