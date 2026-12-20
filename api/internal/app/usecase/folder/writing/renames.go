package writing

import "context"

type Renames interface {
	Rename(
		ctx context.Context,
		space string,
		id string,
		label string,
	) error
}
