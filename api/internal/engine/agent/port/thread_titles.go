package port

import "context"

type ThreadTitles interface {
	RenameThread(
		ctx context.Context,
		threadID string,
		title string,
		source string,
	) error
}
