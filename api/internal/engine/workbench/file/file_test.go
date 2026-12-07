package file_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
)

func TestNewIgnoreMatcher(t *testing.T) {
	root := t.TempDir()
	matcher := file.NewIgnoreMatcher([]file.IgnoreSource{{Base: root, Lines: []string{"*.log"}}})

	assert.True(t, matcher.MatchFile(filepath.Join(root, "a.log")))
	assert.False(t, matcher.MatchFile(filepath.Join(root, "a.txt")))
}

func TestDefaultExcludeNames(t *testing.T) {
	assert.ElementsMatch(t, []string{".git", ".svn", ".hg", "CVS", ".DS_Store"}, file.DefaultExcludeNames())
}
