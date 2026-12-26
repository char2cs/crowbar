package pathlock_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/pathlock"
)

func TestTable_WhatExcludesWhat(
	t *testing.T,
) {
	table := pathlock.New()
	cases := []struct {
		name  string
		held  func(context.Context, ...string) (func(), error)
		path  string
		then  func(context.Context, ...string) (func(), error)
		other string
		waits bool
	}{
		{"one file twice", table.File, "/r/f", table.File, "/r/f", true},
		{"two spellings of one name", table.File, "/r/File.md", table.File, "/r/file.md", true},
		{"two files", table.File, "/r/f", table.File, "/r/g", false},
		{"a file under a saved file name", table.File, "/r/f", table.File, "/r/f/g", false},
		{"a save under a changing folder", table.Tree, "/r/dir", table.File, "/r/dir/sub/f", true},
		{"a change over a save", table.File, "/r/dir/sub/f", table.Tree, "/r/dir", true},
		{"a save beside a changing folder", table.Tree, "/r/node_modules", table.File, "/r/src/f", false},
		{"a save in another root", table.Tree, "/r/node_modules", table.File, "/s/node_modules/f", false},
		{"a sibling sharing a prefix", table.Tree, "/r/dir", table.File, "/r/dir2/f", false},
		{"nested roots changing", table.Tree, "/space/wt", table.Tree, "/space/wt/dir", true},
		{"the whole disk", table.Tree, "/", table.File, "/r/f", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			release, err := tc.held(context.Background(), tc.path)
			require.NoError(t, err)
			defer release()

			assert.Equal(t, tc.waits, isTaken(tc.then, tc.other))
		})
	}
}

func isTaken(
	lock func(context.Context, ...string) (func(), error),
	path string,
) bool {
	now, cancel := context.WithCancel(context.Background())
	cancel()
	release, err := lock(now, path)
	if err != nil {
		return true
	}
	release()
	return false
}
