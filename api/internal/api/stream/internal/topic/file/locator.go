package file

import "context"

type Locator interface {
	Locate(
		ctx context.Context,
		id string,
	) (
		at Location,
		err error,
	)
}
