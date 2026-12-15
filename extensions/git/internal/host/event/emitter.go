package event

import (
	"strconv"

	witevents "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/events"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
)

type Emitter struct {
	imports Imports
}

func New(imports Imports) Emitter {
	return Emitter{imports: imports}
}

func (e Emitter) Emit(
	name string,
	payload string,
) error {
	result := e.imports.Emit(name, witevents.JSON(payload))
	if failure := result.Err(); failure != nil {
		return decodeError(*failure)
	}
	return nil
}

const conflictMessage = "revision "

func decodeError(failure types.Error) guest.Error {
	if denial := failure.Denied(); denial != nil {
		return decodeDenial(*denial)
	}
	if revision := failure.Conflict(); revision != nil {
		return guest.Error{
			Kind:     guest.KindConflict,
			Message:  conflictMessage + strconv.FormatUint(*revision, 10),
			Revision: *revision,
		}
	}
	return decodeText(failure)
}

func decodeDenial(denial types.Denial) guest.Error {
	if refused := denial.Refused(); refused != nil {
		return guest.Refused(*refused)
	}
	return guest.NeedsApproval(*denial.NeedsApproval())
}

func decodeText(failure types.Error) guest.Error {
	texted := []struct {
		kind guest.ErrorKind
		text *string
	}{
		{guest.KindUnavailable, failure.Unavailable()},
		{guest.KindInvalid, failure.Invalid()},
		{guest.KindNotFound, failure.NotFound()},
		{guest.KindFailed, failure.Failed()},
	}
	for _, candidate := range texted {
		if candidate.text != nil {
			return guest.Error{Kind: candidate.kind, Message: *candidate.text}
		}
	}
	return decodeBare(failure)
}

func decodeBare(failure types.Error) guest.Error {
	bare := []struct {
		kind    guest.ErrorKind
		present bool
	}{
		{guest.KindTimeout, failure.Timeout()},
		{guest.KindCancelled, failure.Cancelled()},
		{guest.KindFull, failure.Full()},
	}
	for _, candidate := range bare {
		if candidate.present {
			return guest.Error{Kind: candidate.kind, Message: string(candidate.kind)}
		}
	}
	return guest.Failed(failure.String())
}
