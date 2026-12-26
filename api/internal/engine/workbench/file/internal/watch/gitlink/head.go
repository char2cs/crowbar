package gitlink

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	linkName   = ".git"
	linkPrefix = "gitdir: "
	headName   = "HEAD"
)

func HeadOf(
	root string,
) (
	path string,
	linked bool,
) {
	content, err := fs.ReadFile(os.DirFS(root), linkName)
	if err != nil {
		return "", false
	}
	gitDir, found := strings.CutPrefix(strings.TrimSpace(string(content)), linkPrefix)
	if !found {
		return "", false
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(root, gitDir)
	}
	return filepath.Join(gitDir, headName), true
}
