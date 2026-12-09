package lifecycle

import "context"

type DueAnnouncer interface {
	MoveDue(
		ctx context.Context,
		spaceID string,
		payload DuePayload,
	) error
}
