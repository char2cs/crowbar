package tree

import (
	"cmp"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
)

func compareNodes(
	left model.FileNode,
	right model.FileNode,
) int {
	leftIsDir := left.Type == model.FileNodeTypeDirectory
	rightIsDir := right.Type == model.FileNodeTypeDirectory
	switch {
	case leftIsDir && !rightIsDir:
		return -1
	case rightIsDir && !leftIsDir:
		return 1
	}
	return cmp.Compare(left.Name, right.Name)
}
