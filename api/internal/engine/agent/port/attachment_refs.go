package port

import "context"

type AttachmentRefs interface {
	RestoreDurableRefs(
		ctx context.Context,
		chatID string,
		text string,
	) (
		string,
		error,
	)
}
