package grant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

const reasonNotListed = "not in manifest"

func (a *Approvals) Check(
	ctx context.Context,
	extension extension.ID,
	capability Capability,
) error {
	book, err := a.books.FindByKey(ctx, extension)
	if err != nil {
		return fmt.Errorf("grant: check %s %s: %w", extension, capability, err)
	}
	if book == nil {
		return model.Denied{Denial: model.Refused{Reason: reasonNotListed}}
	}
	index := book.index(capability)
	if index < 0 {
		return model.Denied{Denial: model.Refused{Reason: reasonNotListed}}
	}
	if book.Grants[index].State != Approved {
		return model.Denied{Denial: model.NeedsApproval{Grant: string(capability)}}
	}
	return nil
}
