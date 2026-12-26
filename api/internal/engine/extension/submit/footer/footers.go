package footer

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension/pull"
	"github.com/char2cs/crowbar/api/internal/domain/extension/slot"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

const footerSurface = "new-thread.footer"

type footers struct {
	caller *slotCaller
}

func NewFooters(
	calls submit.Calls,
	slots Slots,
) interface {
	Footer(
		ctx context.Context,
		in pull.Input,
	) (
		pull.Answer,
		error,
	)
} {
	return &footers{caller: &slotCaller{calls: calls, slots: slots}}
}

func (f *footers) Footer(
	ctx context.Context,
	in pull.Input,
) (
	answer pull.Answer,
	err error,
) {
	call := slot.Call{Space: in.Space, Folder: in.Folder, OwnerKey: in.OwnerKey, Mode: slot.ModeNew}
	items, err := f.caller.Slot(ctx, in.Ext, footerSurface, call)
	if err != nil {
		return answer, fmt.Errorf("extension: footer of %s: %w", in.Ext, err)
	}
	for _, item := range items {
		if shown, isFooter := item.(wittypes.SlotItemFooter); isFooter {
			return answerOf(shown.Value), nil
		}
	}
	return answer, nil
}

func answerOf(
	footer wittypes.Footer,
) (
	answer pull.Answer,
) {
	answer.Submit = footer.Submit
	for _, field := range footer.Fields {
		answer.Fields = append(answer.Fields, pull.Field{ID: field.Id, Default: field.Default})
	}
	return answer
}
