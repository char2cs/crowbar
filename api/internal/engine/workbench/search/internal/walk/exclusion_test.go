package walk_test

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/search/internal/walk"
)

type entry struct {
	fs.DirEntry
	name string
}

func (e entry) Name() string {
	return e.name
}

type next bool

func (n next) Skip(
	_ string,
	_ fs.DirEntry,
) bool {
	return bool(n)
}

func TestExcludeSkipsNamedEntriesAndDefersToNext(t *testing.T) {
	tests := []struct {
		name  string
		entry string
		next  next
		want  bool
	}{
		{name: "named", entry: ".git", want: true},
		{name: "unnamed passes", entry: "src", want: false},
		{name: "next skips", entry: "src", next: true, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			skipper := walk.Exclude([]string{".git"}, tt.next)
			require.Equal(t, tt.want, skipper.Skip("/r/"+tt.entry, entry{name: tt.entry}))
		})
	}
}
