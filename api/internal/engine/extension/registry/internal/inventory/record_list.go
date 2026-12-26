package inventory

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/record"
)

type RecordList interface {
	List(
		ctx context.Context,
	) (
		records []record.Entry,
		err error,
	)
}
