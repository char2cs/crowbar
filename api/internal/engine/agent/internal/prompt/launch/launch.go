package launch

import (
	"fmt"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/capability"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/transcript"
)

type SessionLaunch struct {
	ResumeID  string
	Assign    *transcript.AliasLedgerRow
	AfterLoss bool
	RelayID   string
}

func (l SessionLaunch) Steps(
	args capability.SessionArgs,
	d *mapping.AliasDescriptor,
) (
	[]spawn.Step,
	error,
) {
	if l.ResumeID != "" {
		return resumeInjectionSteps(args, d, l.ResumeID), nil
	}
	if l.Assign == nil {
		return nil, nil
	}
	bound, err := transcript.LedgerDecodeBody[transcript.AliasLedgerSessionBound](*l.Assign)
	if err != nil {
		return nil, fmt.Errorf("prompt: assign session: %w", err)
	}
	arg, _ := args.SessionAssignArg(d)
	return sessionArgSteps(arg, bound.SessionID), nil
}
