package pool

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const (
	reasonBusy   = "busy"
	reasonMemory = "memory"
	reasonClosed = "closed"
	reasonLane   = "lane"
)

func busy() error { return fault.Unavailable{Reason: reasonBusy} }

func memory() error { return fault.Unavailable{Reason: reasonMemory} }

func closed() error { return fault.Unavailable{Reason: reasonClosed} }

func unknownLane() error { return fault.Invalid{Reason: reasonLane} }
