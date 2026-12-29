package logstatus

import (
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Fact struct {
	Label string
	Value string
	Tone  wittypes.Tone
	Note  string
}
