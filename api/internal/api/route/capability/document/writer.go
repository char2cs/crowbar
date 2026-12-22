package document

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

type Writer interface {
	Write(
		ctx context.Context,
		target documentview.Ref,
		text string,
		encoding string,
		transport documentview.Transport,
	) (
		ref documentview.Ref,
		err error,
	)
}
