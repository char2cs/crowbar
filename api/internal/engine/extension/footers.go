package extension

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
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
	in domain.PullInput,
) (
	answer domain.PullAnswer,
	err error,
) {
	call := domain.SlotCall{Space: in.Space, Folder: in.Folder, OwnerKey: in.OwnerKey, Mode: domain.SlotModeNew}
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
	answer domain.PullAnswer,
) {
	answer.Submit = footer.Submit
	for _, field := range footer.Fields {
		answer.Fields = append(answer.Fields, domain.PullField{ID: field.Id, Default: field.Default})
	}
	return answer
}
