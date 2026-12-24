package document

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

type Writer interface {
	Write(
		ctx context.Context,
		target documentview.Ref,
		change documentview.Change,
		transport documentview.Transport,
	) (
		written documentview.Revision,
		err error,
	)
}
