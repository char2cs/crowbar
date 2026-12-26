package chat

import "context"

type Titles interface {
	Rename(
		ctx context.Context,
		id string,
		title string,
		source string,
	) error
}
