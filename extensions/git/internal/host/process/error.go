package process

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func decodeError(failure types.Error) guest.Error {
	if denied := failure.Denied(); denied != nil {
		return decodeDenial(*denied)
	}
	if revision := failure.Conflict(); revision != nil {
		return guest.Error{Kind: guest.KindConflict, Message: string(guest.KindConflict), Revision: *revision}
	}
	for _, text := range []struct {
		kind    guest.ErrorKind
		message *string
	}{
		{guest.KindUnavailable, failure.Unavailable()},
		{guest.KindInvalid, failure.Invalid()},
		{guest.KindNotFound, failure.NotFound()},
		{guest.KindFailed, failure.Failed()},
	} {
		if text.message != nil {
			return guest.Error{Kind: text.kind, Message: *text.message}
		}
	}
	return decodeUnit(failure)
}

func decodeDenial(denial types.Denial) guest.Error {
	if reason := denial.NeedsApproval(); reason != nil {
		return guest.NeedsApproval(*reason)
	}
	return guest.Refused(*denial.Refused())
}

func decodeUnit(failure types.Error) guest.Error {
	for _, unit := range []struct {
		kind guest.ErrorKind
		is   bool
	}{
		{guest.KindTimeout, failure.Timeout()},
		{guest.KindCancelled, failure.Cancelled()},
		{guest.KindFull, failure.Full()},
	} {
		if unit.is {
			return guest.Error{Kind: unit.kind, Message: string(unit.kind)}
		}
	}
	return guest.Failed(failure.String())
}
