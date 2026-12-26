package matcher

import (
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
)

type stubEntry struct {
	fs.DirEntry
	dir bool
}

func (e stubEntry) IsDir() bool {
	return e.dir
}

type routingMatcher struct{}

func (routingMatcher) MatchFile(
	absPath string,
) bool {
	return absPath == "/file-hit"
}

func (routingMatcher) MatchDir(
	absPath string,
) bool {
	return absPath == "/dir-hit"
}

func TestSkipper_Skip(
	t *testing.T,
) {
	tests := []struct {
		name string
		path string
		dir  bool
		want bool
	}{
		{"directory uses the directory match", "/dir-hit", true, true},
		{"directory ignores the file match", "/file-hit", true, false},
		{"file uses the file match", "/file-hit", false, true},
		{"file ignores the directory match", "/dir-hit", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := skipper{matcher: routingMatcher{}}.Skip(tc.path, stubEntry{dir: tc.dir})

			assert.Equal(t, tc.want, got)
		})
	}
}
