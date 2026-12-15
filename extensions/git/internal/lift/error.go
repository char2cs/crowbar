package lift

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func Error(failure types.Error) error {
	if denied := failure.Denied(); denied != nil {
		return denial(*denied)
	}
	if revision := failure.Conflict(); revision != nil {
		return guest.Error{Kind: guest.KindConflict, Revision: *revision}
	}
	texts := []struct {
		kind guest.ErrorKind
		text *string
	}{
		{guest.KindUnavailable, failure.Unavailable()},
		{guest.KindInvalid, failure.Invalid()},
		{guest.KindNotFound, failure.NotFound()},
		{guest.KindFailed, failure.Failed()},
	}
	for _, candidate := range texts {
		if candidate.text != nil {
			return guest.Error{Kind: candidate.kind, Message: *candidate.text}
		}
	}
	return bare(failure)
}

func Unit(result cm.Result[types.Error, struct{}, types.Error]) error {
	if failure := result.Err(); failure != nil {
		return Error(*failure)
	}
	return nil
}

func bare(failure types.Error) error {
	flags := []struct {
		kind guest.ErrorKind
		set  bool
	}{
		{guest.KindTimeout, failure.Timeout()},
		{guest.KindCancelled, failure.Cancelled()},
		{guest.KindFull, failure.Full()},
	}
	for _, candidate := range flags {
		if candidate.set {
			return guest.Error{Kind: candidate.kind}
		}
	}
	return guest.Failed(failure.String())
}

func denial(denied types.Denial) error {
	if reason := denied.Refused(); reason != nil {
		return guest.Error{Kind: guest.KindRefused, Message: *reason}
	}
	return guest.Error{Kind: guest.KindNeedsApproval, Message: *denied.NeedsApproval()}
}
