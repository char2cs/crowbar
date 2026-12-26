package thread

import "context"

type Titles interface {
	RenameThread(
		ctx context.Context,
		threadID string,
		title string,
		source string,
	) error
}
