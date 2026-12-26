package file

import "context"

type Changer interface {
	Copy(
		ctx context.Context,
		id string,
		source string,
		dest string,
	) error
	Rename(
		ctx context.Context,
		id string,
		oldPath string,
		newPath string,
	) error
	Delete(
		ctx context.Context,
		id string,
		path string,
	) error
}
