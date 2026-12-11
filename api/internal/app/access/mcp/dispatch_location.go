package mcp

import domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"

type dispatchLocation struct {
	caller    DispatchCaller
	tree      domainfolder.Tree
	spaceRoot string
}
