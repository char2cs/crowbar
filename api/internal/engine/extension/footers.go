package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/pull"
	"github.com/char2cs/crowbar/api/internal/domain/slot"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const footerSurface = "new-thread.footer"

type Footers struct {
	caller *SlotCaller
}

func NewFooters(
	caller *SlotCaller,
) *Footers {
	return &Footers{caller: caller}
}

func (f *Footers) Footer(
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
		if shown, isFooter := item.(runtime.SlotItemFooter); isFooter {
			return answerOf(shown.Value), nil
		}
	}
	return answer, nil
}

func answerOf(
	footer runtime.Footer,
) (
	answer pull.Answer,
) {
	answer.Submit = footer.Submit
	for _, field := range footer.Fields {
		answer.Fields = append(answer.Fields, pull.Field{ID: field.Id, Default: field.Default})
	}
	return answer
}
