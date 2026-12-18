package record

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record/internal/lifecycle"

type Desired = lifecycle.Desired
type State = lifecycle.State

const (
	DesiredEnabled         = lifecycle.DesiredEnabled
	DesiredDisabled        = lifecycle.DesiredDisabled
	DesiredUninstalling    = lifecycle.DesiredUninstalling
	StateOff               = lifecycle.StateOff
	StateIdle              = lifecycle.StateIdle
	StateRunning           = lifecycle.StateRunning
	StateBackoff           = lifecycle.StateBackoff
	StateCrashed           = lifecycle.StateCrashed
	StateNeedsNewerCrowbar = lifecycle.StateNeedsNewerCrowbar
	StateQueueFailed       = lifecycle.StateQueueFailed
)
