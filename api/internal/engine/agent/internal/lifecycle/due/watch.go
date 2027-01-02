package due

import (
	"context"
)

type Watch interface {
	Drive
	Resume(
		ctx context.Context,
	) error
}
