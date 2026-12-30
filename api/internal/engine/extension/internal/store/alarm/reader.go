package alarm

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Reader interface {
	Of(
		ctx context.Context,
		owner extension.ID,
	) (
		records []Record,
		err error,
	)
	All(
		ctx context.Context,
	) (
		records []Record,
		err error,
	)
}
