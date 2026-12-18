package fileuri

import (
	"path/filepath"
	"strings"
)

const (
	fileURIScheme   = "file://"
	parentDirectory = ".."
)

func PathFromURI(
	uri string,
) string {
	return strings.TrimPrefix(uri, fileURIScheme)
}

func URIFromPath(
	path string,
) string {
	return fileURIScheme + path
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

func AbsPath(
	worktreePath string,
	filePath string,
) string {
	if filepath.IsAbs(filePath) {
		return filePath
	}
	return filepath.Join(worktreePath, filePath)
}
