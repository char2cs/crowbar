package storage

import (
	"errors"
	"strconv"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"go.bytecodealliance.org/cm"
)

type client struct {
	imports Imports
}

func (c client) get(key string) (
	current record,
	found bool,
	err error,
) {
	result := c.imports.Get(key)
	if failure := result.Err(); failure != nil {
		return record{}, false, decodeError(*failure)
	}
	entry := result.OK().Some()
	if entry == nil {
		return record{}, false, nil
	}
	return record{value: entry.Value.Slice(), revision: entry.Revision}, true, nil
}

func (c client) set(
	key string,
	value []byte,
	ifRevision cm.Option[uint64],
) error {
	result := c.imports.Set(key, cm.ToList(value), ifRevision)
	if failure := result.Err(); failure != nil {
		return decodeError(*failure)
	}
	return nil
}

func (c client) delete(
	key string,
	ifRevision cm.Option[uint64],
) error {
	result := c.imports.Delete(key, ifRevision)
	if failure := result.Err(); failure != nil {
		return decodeError(*failure)
	}
	return nil
}

func (c client) list(prefix string) (
	keys []string,
	err error,
) {
	result := c.imports.List(prefix)
	if failure := result.Err(); failure != nil {
		return nil, decodeError(*failure)
	}
	return result.OK().Slice(), nil
}

func conflictRevision(err error) (
	revision uint64,
	conflicted bool,
) {
	var failure guest.Error
	if errors.As(err, &failure) && failure.Kind == guest.KindConflict {
		return failure.Revision, true
	}
	return 0, false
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
