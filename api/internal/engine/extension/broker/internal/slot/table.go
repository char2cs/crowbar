package slot

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Table interface {
	Acquire(ctx context.Context, owner extension.ID, lane Lane) (err error)
	Release(owner extension.ID)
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
		running:  make(map[extension.ID]int),
	}
}
