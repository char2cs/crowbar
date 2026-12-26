package file

import "context"

type Maker interface {
	CreateFile(
		ctx context.Context,
		id string,
		path string,
	) error
	CreateDir(
		ctx context.Context,
		id string,
		path string,
	) error
}
