package system

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
)

const (
	pathParam = "path"
	dirsFirst = -1
	filesLast = 1
)

var ErrNotDir = errors.New("path is not a directory")

func Browse(c *gin.Context) {
	path := c.Query(pathParam)
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			response.WriteErr(c, http.StatusInternalServerError, "could not resolve a home directory")
			return
		}
		path = home
	}
	if !filepath.IsAbs(path) {
		response.WriteErr(c, http.StatusBadRequest, "path must be absolute")
		return
	}
	entries, err := listDir(path)
	if err != nil {
		response.WriteErr(c, http.StatusBadRequest, err.Error())
		return
	}
	response.WriteQueryOK(c, entries)
}

func listDir(
	path string,
) (
	entries []BrowseEntry,
	err error,
) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read path: %w", err)
	}
	if !info.IsDir() {
		return nil, ErrNotDir
	}
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read directory: %w", err)
	}
	entries = make([]BrowseEntry, 0, len(dirEntries))
	for _, e := range dirEntries {
		entries = append(entries, browseEntry(path, e))
	}
	slices.SortFunc(entries, compareEntries)
	return entries, nil
}

func browseEntry(
	dir string,
	e os.DirEntry,
) BrowseEntry {
	child := filepath.Join(dir, e.Name())
	return BrowseEntry{Name: e.Name(), Path: child, IsDir: isDirEntry(child, e)}
}

func isDirEntry(
	child string,
	e os.DirEntry,
) bool {
	isLink := e.Type()&os.ModeSymlink != 0
	if !isLink {
		return e.IsDir()
	}
	info, err := os.Stat(child)
	return err == nil && info.IsDir()
}

func compareEntries(
	a BrowseEntry,
	b BrowseEntry,
) int {
	switch {
	case a.IsDir && !b.IsDir:
		return dirsFirst
	case b.IsDir && !a.IsDir:
		return filesLast
	default:
		return strings.Compare(a.Name, b.Name)
	}
}
