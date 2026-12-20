package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Table interface {
	Acquire(ctx context.Context, owner domain.ExtensionID, lane Lane) (err error)
	Release(owner domain.ExtensionID)
}

func NewTable(
	perOwner int,
	total int,
) (
	table Table,
) {
	return &quota{
		perOwner: perOwner,
		total:    total,
		running:  make(map[domain.ExtensionID]int),
	}
}
