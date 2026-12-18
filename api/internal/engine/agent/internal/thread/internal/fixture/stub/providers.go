package stub

import (
	"context"
)

type Providers struct{}

func (Providers) RequireEnabled(
	context.Context,
	string,
) error {
	return nil
}
