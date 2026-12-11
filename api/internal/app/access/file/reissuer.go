package file

import "context"

type Reissuer interface {
	Reissue(
		ctx context.Context,
		space string,
	) error
}
