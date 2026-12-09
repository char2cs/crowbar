package lifecycle

import "context"

type CapabilitiesPrompts interface {
	Submit(
		ctx context.Context,
		threadID string,
		text string,
		requestID string,
	) error
}
