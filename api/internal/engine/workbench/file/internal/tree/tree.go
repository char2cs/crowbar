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
		nodes = append(nodes, newNode(dir, entry))
	}
	slices.SortFunc(nodes, compareNodes)
	return nodes, nil
}

func newNode(
	dir string,
	entry os.DirEntry,
) model.FileNode {
	return model.FileNode{
		Name: entry.Name(),
		Path: filepath.Join(dir, entry.Name()),
		Type: nodeTypeOf(entry),
	}
}

func nodeTypeOf(entry os.DirEntry) model.FileNodeType {
	if entry.IsDir() {
		return model.FileNodeTypeDirectory
	}
	return model.FileNodeTypeFile
}
