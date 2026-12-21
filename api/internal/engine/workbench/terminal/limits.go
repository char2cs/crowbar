package terminal

import "github.com/char2cs/crowbar/api/internal/engine/workbench/terminal/internal/ceiling"

type Limits = ceiling.Limits

func DefaultLimits() Limits {
	return ceiling.DefaultLimits()
}
