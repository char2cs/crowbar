package document

import (
	"context"

	access "github.com/char2cs/crowbar/api/internal/app/access/document"
)

type Writer interface {
	Write(
		ctx context.Context,
		target access.Ref,
		text string,
		encoding string,
		transport access.Transport,
	) (
		ref access.Ref,
		err error,
	)
}
