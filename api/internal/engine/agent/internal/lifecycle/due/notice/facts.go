package notice

import (
	"context"
)

type Facts interface {
	MoveDue(
		ctx context.Context,
		spaceID string,
		payload Payload,
	) error
}
