package branchout

import (
	"fmt"

	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

const (
	scheduledNamed     = "Scheduled: when this turn ends, this conversation continues on a new branch %q."
	scheduledGenerated = "Scheduled: when this turn ends, this conversation continues on a new branch with a " +
		"generated name. Rename it with set_branch_name to a short descriptive one."
)

func (s *Service) BranchOut(
	call guest.Call,
	args string,
) (
	outcome guest.ToolOutcome,
	err error,
) {
	name, err := decodeName(args)
	if err != nil {
		return guest.ToolOutcome{}, err
	}
	if err = s.schedule(call, name); err != nil {
		return guest.ToolOutcome{}, err
	}
	return guest.ToolOutcome{Result: guest.ToolResult{Text: scheduledText(name)}}, nil
}

func scheduledText(name string) string {
	if name == "" {
		return scheduledGenerated
	}
	return fmt.Sprintf(scheduledNamed, name)
}
