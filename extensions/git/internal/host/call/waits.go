package call

import (
	"fmt"
	"strconv"

	witcalls "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/calls"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/guest"
	"github.com/char2cs/crowbar/extensions/git/internal/review"
	"go.bytecodealliance.org/cm"
)

type Waits struct {
	imports Imports
}

func New(imports Imports) Waits {
	return Waits{imports: imports}
}

func (c Waits) Pending(
	timeoutMS uint64,
	onTimeout guest.ToolResult,
	topic string,
) (
	waitID string,
	err error,
) {
	return c.imports.Pending(timeoutMS, encodeResult(onTimeout), topic), nil
}

func (c Waits) List(topic string) []string {
	waits := c.imports.List(topic)
	return waits.Slice()
}

func (c Waits) Complete(
	waitID string,
	value review.ToolResult,
) error {
	result := c.imports.Complete(waitID, encodeResult(guest.ToolResult{Text: value.Text}))
	if failure := result.Err(); failure != nil {
		return fmt.Errorf("call: complete %s: %w", waitID, decodeError(*failure))
	}
	return nil
}

func encodeResult(result guest.ToolResult) witcalls.ToolResult {
	images := make([]cm.Tuple[string, cm.List[uint8]], 0, len(result.Images))
	for _, image := range result.Images {
		images = append(images, cm.Tuple[string, cm.List[uint8]]{F0: image.Name, F1: cm.ToList(image.Data)})
	}
	return witcalls.ToolResult{Text: result.Text, Images: cm.ToList(images), IsError: result.IsError}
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
