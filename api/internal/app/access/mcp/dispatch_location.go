package mcp

import (
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type dispatchLocation struct {
	caller    DispatchCaller
	tree      tree.Tree
	spaceRoot string
}
