package creation

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/app/model"
)

type Creation interface {
	Create(
		ctx context.Context,
		req CreateRequest,
	) (
		view model.ThreadView,
		err error,
	)
}

func New(
	creator Creator,
	submitter Submitter,
) Creation {
	return &creationService{creator: creator, submitter: submitter}
}
