package naming

import (
	"context"
)

type Renamer interface {
	Rename(
		ctx context.Context,
		space string,
		id string,
		label string,
	) error
}
