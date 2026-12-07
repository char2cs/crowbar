package migration

import "github.com/char2cs/crowbar/api/internal/domain/tree"

type LegacyChat struct {
	ID        string
	Workspace string
	Placement tree.Placement
}
