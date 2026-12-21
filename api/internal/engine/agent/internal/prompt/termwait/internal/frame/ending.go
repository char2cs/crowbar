package frame

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/provider"
)

type Ending struct {
	Runner model.Runner
	Notice provider.TerminalNotice
}
