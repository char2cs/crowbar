package tree_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/tree"
)

func TestDefaultExcludeNames(t *testing.T) {
	assert.ElementsMatch(t, []string{".git", ".svn", ".hg", "CVS", ".DS_Store"}, tree.DefaultExcludeNames())
}

func TestIsDefaultExcluded(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{".git", true},
		{".svn", true},
		{".hg", true},
		{"CVS", true},
		{".DS_Store", true},
		{"cvs", false},
		{".gitignore", false},
		{"src", false},
		{"", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tree.IsDefaultExcluded(tc.name))
		})
	}
}

func TestDefaultExcludeNamesAreAllExcluded(t *testing.T) {
	for _, name := range tree.DefaultExcludeNames() {
		assert.True(t, tree.IsDefaultExcluded(name), name)
	}
}
