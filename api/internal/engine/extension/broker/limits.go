package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/process"
)

type Limits = model.Limits

func DefaultLimits() (limits Limits) {
	return process.DefaultLimits()
}
