package arrangement

import "context"

type Deletes interface {
	Folder(
		ctx context.Context,
		space string,
		id string,
	) error
}
