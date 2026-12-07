package process

import (
	"time"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	stopGrace = 5 * time.Second
	drainWait = 10 * time.Second
)

func DefaultLimits() (limits brokermodel.Limits) {
	return brokermodel.Limits{
		PerOwner:       model.ProcessesPerExtension,
		Total:          model.ProcessesTotal,
		ChildBuffer:    model.ProcessChildBuffer,
		CallOutput:     model.ProcessCallOutput,
		DefaultTimeout: model.DefaultProcessTimeout,
		MaxTimeout:     model.MaxProcessTimeout,
		Grace:          stopGrace,
		DrainWait:      drainWait,
	}
}

func clampTimeout(
	l brokermodel.Limits,
	requested time.Duration,
) (
	limit time.Duration,
	err error,
) {
	if requested < 0 {
		return 0, model.Invalid{Reason: "timeout out of range"}
	}
	if requested == 0 {
		return l.DefaultTimeout, nil
	}
	return min(requested, l.MaxTimeout), nil
}
