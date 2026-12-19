package chat

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/node"
)

type Chat struct {
	ID        string
	Workspace string
	Placement node.Placement
}
