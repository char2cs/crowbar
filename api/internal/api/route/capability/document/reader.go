package document

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model/documentview"
)

type Reader interface {
	Read(
		ctx context.Context,
		target documentview.Ref,
		transport documentview.Transport,
	) (
		doc documentview.Document,
		err error,
	)
}
