package request

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/session"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/target"
	threadrecord "github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/record"
)

type Request struct {
	Record threadrecord.Record
	ID     string
	Text   string
	Live   session.Runner
	Target target.Target
}
