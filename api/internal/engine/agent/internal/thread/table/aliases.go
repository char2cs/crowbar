package table

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table/internal/exit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table/internal/roster"
)

type View = roster.View

type Claim[X any] = exit.Claim[X]
