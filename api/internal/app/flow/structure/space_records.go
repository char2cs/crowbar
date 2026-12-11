package structure

import "context"

type SpaceRecords interface {
	Delete(
		ctx context.Context,
		id string,
	) error
}
