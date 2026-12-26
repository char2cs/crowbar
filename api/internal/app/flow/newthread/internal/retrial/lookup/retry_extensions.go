package lookup

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/domain/operation/call"
)

type RetryExtensions interface {
	Submit(
		ctx context.Context,
		call call.RetryCall,
	) (
		submit.Result,
		error,
	)
}
