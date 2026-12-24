package tree

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/ignore"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/safepath"
)

func List(
	root string,
	dir string,
) (
	nodes []model.FileNode,
	err error,
) {
	full, err := safepath.Resolve(root, dir)
	if err != nil {
		return nil, fmt.Errorf("tree: readdir %s: %w", dir, err)
	}
	entries, err := os.ReadDir(full)
	if err != nil {
		return nil, fmt.Errorf("tree: readdir %s: %w", dir, err)
	}
	nodes = make([]model.FileNode, 0, len(entries))
	for _, entry := range entries {
		if ignore.IsExcluded(entry.Name()) {
			continue
		}
		nodes = append(nodes, newNode(root, dir, entry))
	}
	slices.SortFunc(nodes, compareNodes)
	return nodes, nil
}

func newNode(
	root string,
	dir string,
	entry os.DirEntry,
) model.FileNode {
	path := filepath.Join(dir, entry.Name())
	return model.FileNode{
		Name: entry.Name(),
		Path: path,
		Type: nodeTypeOf(root, path, entry),
	}
}

func nodeTypeOf(
	root string,
	path string,
	entry os.DirEntry,
) model.FileNodeType {
	if entry.IsDir() {
		return model.FileNodeTypeDirectory
	}
	isLink := entry.Type()&os.ModeSymlink != 0
	if isLink && leadsToAFolder(root, path) {
		return model.FileNodeTypeDirectory
	}
	return model.FileNodeTypeFile
}

func leadsToAFolder(
	root string,
	path string,
) bool {
	full, err := safepath.Resolve(root, path)
	if err != nil {
		return false
	}
	target, targetErr := filepath.EvalSymlinks(full)
	parent, parentErr := filepath.EvalSymlinks(filepath.Dir(full))
	if targetErr != nil || parentErr != nil {
		return false
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() {
		return false
	}
	return !holds(target, parent)
}

func holds(
	folder string,
	path string,
) bool {
	rel, err := filepath.Rel(folder, path)
	return err == nil && filepath.IsLocal(rel)
}
