package pool

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	reasonBusy   = "busy"
	reasonMemory = "memory"
	reasonClosed = "closed"
	reasonLane   = "lane"
)

func busy() error { return model.Unavailable{Reason: reasonBusy} }

func memoryExhausted() error { return model.Unavailable{Reason: reasonMemory} }

func closed() error { return model.Unavailable{Reason: reasonClosed} }

func unknownLane() error { return model.Invalid{Reason: reasonLane} }
