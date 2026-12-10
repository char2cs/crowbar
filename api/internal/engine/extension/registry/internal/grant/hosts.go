package grant

import (
	"context"
	"fmt"
	"slices"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func (a *Approvals) Hosts(
	ctx context.Context,
	extension domain.ExtensionID,
) (
	hosts []string,
	err error,
) {
	book, err := a.books.FindByKey(ctx, extension)
	if err != nil {
		return nil, fmt.Errorf("grant: hosts %s: %w", extension, err)
	}
	if book == nil {
		return nil, nil
	}
	for _, item := range book.Grants {
		if item.State == Approved && item.Capability.isNet() {
			hosts = append(hosts, item.Capability.host())
		}
	}
	slices.Sort(hosts)
	return hosts, nil
}
