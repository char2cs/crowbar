package guest

import "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"

func ErrorOf(failure types.Error) Error {
	if denial := failure.Denied(); denial != nil {
		return denialOf(*denial)
	}
	if revision := failure.Conflict(); revision != nil {
		return Error{Kind: KindConflict, Revision: *revision}
	}
	texted := []struct {
		kind ErrorKind
		text *string
	}{
		{KindUnavailable, failure.Unavailable()},
		{KindInvalid, failure.Invalid()},
		{KindNotFound, failure.NotFound()},
		{KindFailed, failure.Failed()},
	}
	for _, candidate := range texted {
		if candidate.text != nil {
			return Error{Kind: candidate.kind, Message: *candidate.text}
		}
	}
	return bareErrorOf(failure)
}

func denialOf(denial types.Denial) Error {
	if refused := denial.Refused(); refused != nil {
		return Refused(*refused)
	}
	return NeedsApproval(*denial.NeedsApproval())
}

func bareErrorOf(failure types.Error) Error {
	bare := []struct {
		kind    ErrorKind
		present bool
	}{
		{KindTimeout, failure.Timeout()},
		{KindCancelled, failure.Cancelled()},
		{KindFull, failure.Full()},
	}
	for _, candidate := range bare {
		if candidate.present {
			return Error{Kind: candidate.kind}
		}
	}
	return Failed(failure.String())
}
