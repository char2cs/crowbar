package port

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension/submit"
)

type SubmitExtensions interface {
	Submit(
		ctx context.Context,
		call submit.Call,
	) (
		submit.Result,
		error,
	)
}
