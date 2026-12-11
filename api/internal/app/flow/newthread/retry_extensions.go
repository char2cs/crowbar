package newthread

import (
	"context"
)

type RetryExtensions interface {
	Submit(
		ctx context.Context,
		call RetryCall,
	) (
		SubmitResult,
		error,
	)
}
