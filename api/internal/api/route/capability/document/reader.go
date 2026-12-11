package document

import (
	"context"

	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

type Reader interface {
	Read(
		ctx context.Context,
		target access.Ref,
		transport access.Transport,
	) (
		doc access.Document,
		err error,
	)
}
