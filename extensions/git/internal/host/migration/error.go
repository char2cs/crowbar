package migration

import (
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

func decodeError(failure *types.Error) guest.Error {
	if denied := failure.Denied(); denied != nil {
		return decodeDenial(denied)
	}
	if revision := failure.Conflict(); revision != nil {
		return guest.Error{Kind: guest.KindConflict, Revision: *revision}
	}
	for kind, text := range map[guest.ErrorKind]*string{
		guest.KindUnavailable: failure.Unavailable(),
		guest.KindInvalid:     failure.Invalid(),
		guest.KindNotFound:    failure.NotFound(),
		guest.KindFailed:      failure.Failed(),
	} {
		if text != nil {
			return guest.Error{Kind: kind, Message: *text}
		}
	}
	return decodeBare(failure)
}

func decodeDenial(denial *types.Denial) guest.Error {
	if refused := denial.Refused(); refused != nil {
		return guest.Refused(*refused)
	}
	return guest.NeedsApproval(*denial.NeedsApproval())
}

func decodeBare(failure *types.Error) guest.Error {
	if failure.Timeout() {
		return guest.Error{Kind: guest.KindTimeout}
	}
	if failure.Cancelled() {
		return guest.Error{Kind: guest.KindCancelled}
	}
	if failure.Full() {
		return guest.Error{Kind: guest.KindFull}
	}
	return guest.Failed(failure.String())
}
