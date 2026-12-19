package submit

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const footerSurface = "new-thread.footer"

type footers struct {
	caller *slotCaller
}

func NewFooters(
	host Host,
) interface {
	Footer(
		ctx context.Context,
		in domain.PullInput,
	) (
		domain.PullAnswer,
		error,
	)
} {
	return &footers{caller: &slotCaller{host: host}}
}

func (f *footers) Footer(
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
		if shown, isFooter := item.(runtime.SlotItemFooter); isFooter {
			return answerOf(shown.Value), nil
		}
	}
	return answer, nil
}

func answerOf(
	footer runtime.Footer,
) (
	answer domain.PullAnswer,
) {
	answer.Submit = footer.Submit
	for _, field := range footer.Fields {
		answer.Fields = append(answer.Fields, domain.PullField{ID: field.Id, Default: field.Default})
	}
	return answer
}
