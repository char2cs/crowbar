package listing

import (
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

type Thread struct {
	agent.Thread
	Placement domainfolder.Placement
}
