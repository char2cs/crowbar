package process

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const (
	stopGrace = 5 * time.Second
	drainWait = 10 * time.Second
)

type Limits struct {
	PerOwner       int
	Total          int
	ChildBuffer    int
	CallOutput     int
	DefaultTimeout time.Duration
	MaxTimeout     time.Duration
	Grace          time.Duration
	DrainWait      time.Duration
}

func DefaultLimits() (limits Limits) {
	return Limits{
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

func (l Limits) timeout(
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
