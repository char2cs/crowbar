package repair

import (
	"context"
)

type Compactions interface {
	End(
		ctx context.Context,
	) error
}
