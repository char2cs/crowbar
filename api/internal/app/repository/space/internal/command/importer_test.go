package command_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	repo "github.com/char2cs/crowbar/api/internal/app/repository/space"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
)

type importerCase struct {
	name   string
	runs   []space.Space
	want   []space.Space
	refuse problem.Code
}

func TestImporter_Import(t *testing.T) {
	carried := space.Space{ID: "s1", Name: "Work", Root: "/work", Icon: space.Icon{Emoji: "x"}, Order: 2}
	tests := []importerCase{
		{"carries a space as it was", []space.Space{carried}, []space.Space{carried}, ""},
		{"a second run changes nothing", []space.Space{carried, carried}, []space.Space{carried}, ""},
		{"a space without an id is refused", []space.Space{{Name: "Work"}}, []space.Space{}, problem.InvalidArgument},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c importerCase) check(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "space.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		sqlDB, err := db.DB()
		require.NoError(t, err)
		require.NoError(t, sqlDB.Close())
	})
	roles, err := repo.New(db)
	require.NoError(t, err)
	importer, reader := roles.Importer, roles.Reader

	var got error
	for _, imported := range c.runs {
		got = importer.Import(ctx, imported)
	}

	assert.Equal(t, c.refuse, codeOf(got))
	listed, err := reader.List(ctx)
	require.NoError(t, err)
	assert.Equal(t, c.want, listed)
}

func codeOf(
	err error,
) problem.Code {
	if err == nil {
		return ""
	}
	return problem.CodeOf(err)
}
