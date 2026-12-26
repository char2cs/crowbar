package fileuri

import (
	"path/filepath"
	"strings"
)

const parentDirectory = ".."

func AbsPath(
	worktreePath string,
	filePath string,
) string {
	if filepath.IsAbs(filePath) {
		return filePath
	}
	return filepath.Join(worktreePath, filePath)
}

func WorkspaceRelPath(
	worktreePath string,
	path string,
) string {
	if worktreePath == "" || !filepath.IsAbs(path) {
		return path
	}
	rel, err := filepath.Rel(worktreePath, path)
	if err != nil {
		return path
	}
	if rel == parentDirectory || strings.HasPrefix(rel, parentDirectory+string(filepath.Separator)) {
		return path
	}
	return rel
}
