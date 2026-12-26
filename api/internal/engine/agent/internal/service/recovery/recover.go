package recovery

import (
	"context"
)

type Recover interface {
	Run(
		ctx context.Context,
	) error
}
