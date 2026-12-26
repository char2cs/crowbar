package surface

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/wire"
)

const (
	Chat     = "chat"
	Terminal = "terminal"
)

type Spec struct {
	Channel   wire.Channel `yaml:"channel"`
	StartHere bool         `yaml:"start_here"`
}

func KnownKind(name string) bool {
	return name == Chat || name == Terminal
}
