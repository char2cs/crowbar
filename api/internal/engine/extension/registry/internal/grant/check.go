package grant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
)

const reasonNotListed = "not in manifest"

func (a *Approvals) Check(
	ctx context.Context,
	extension domain.ExtensionID,
	capability Capability,
) error {
	book, err := a.books.FindByKey(ctx, extension)
	if err != nil {
		return fmt.Errorf("grant: check %s %s: %w", extension, capability, err)
	}
	if book == nil {
		return verdict.Denied{Denial: verdict.Refused{Reason: reasonNotListed}}
	}
	index := book.index(capability)
	if index < 0 {
		return verdict.Denied{Denial: verdict.Refused{Reason: reasonNotListed}}
	}
	if book.Grants[index].State != Approved {
		return verdict.Denied{Denial: verdict.NeedsApproval{Grant: string(capability)}}
	}
	return nil
}
