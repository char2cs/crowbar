package newthread

import "context"

type SubmitExtensions interface {
	Submit(
		ctx context.Context,
		call SubmitCall,
	) (
		SubmitResult,
		error,
	)
}
