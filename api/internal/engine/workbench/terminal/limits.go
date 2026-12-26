package terminal

import "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/session/ceiling"

type Limits = ceiling.Limits

func DefaultLimits() Limits {
	return ceiling.DefaultLimits()
}
