package due

import (
	"context"
)

type Announcer interface {
	MoveDue(
		ctx context.Context,
		spaceID string,
		payload Payload,
	) error
}
