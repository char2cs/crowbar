package attachment

import (
	"context"
)

type Attachment interface {
	Exists(
		ctx context.Context,
		sessionID string,
	) bool
	Attach(
		ctx context.Context,
		sessionID string,
		reader Reader,
		writer Writer,
	) error
}
