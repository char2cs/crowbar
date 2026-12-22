package frame

import (
	"github.com/char2cs/crowbar/api/internal/app/access/mcp/internal/caller"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
)

type Location struct {
	Caller    caller.Caller
	Tree      tree.Tree
	SpaceRoot string
}
