package host

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/host/handover"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
)

func Error(
	release handover.Release,
	failure types.Error,
) error {
	if denied := failure.Denied(); denied != nil {
		return denial(release, *denied)
	}
	if revision := failure.Conflict(); revision != nil {
		return problem.Error{Kind: problem.KindConflict, Revision: *revision}
	}
	texts := []struct {
		kind problem.ErrorKind
		text *string
	}{
		{problem.KindUnavailable, failure.Unavailable()},
		{problem.KindInvalid, failure.Invalid()},
		{problem.KindNotFound, failure.NotFound()},
		{problem.KindFailed, failure.Failed()},
	}
	for _, candidate := range texts {
		if candidate.text != nil {
			return problem.Error{Kind: candidate.kind, Message: handover.Text(release, *candidate.text)}
		}
	}
	return bare(failure)
}

func Unit(
	release handover.Release,
	result cm.Result[types.Error, struct{}, types.Error],
) error {
	if failure := result.Err(); failure != nil {
		return Error(release, *failure)
	}
	return nil
}

func bare(failure types.Error) error {
	flags := []struct {
		kind problem.ErrorKind
		set  bool
	}{
		{problem.KindTimeout, failure.Timeout()},
		{problem.KindCancelled, failure.Cancelled()},
		{problem.KindFull, failure.Full()},
	}
	for _, candidate := range flags {
		if candidate.set {
			return problem.Error{Kind: candidate.kind}
		}
	}
	return problem.Failed(failure.String())
}

func denial(
	release handover.Release,
	denied types.Denial,
) error {
	if reason := denied.Refused(); reason != nil {
		return problem.Error{Kind: problem.KindRefused, Message: handover.Text(release, *reason)}
	}
	return problem.Error{Kind: problem.KindNeedsApproval, Message: handover.Text(release, *denied.NeedsApproval())}
}
