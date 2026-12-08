package containment

import "context"

type SafemodeDisabler interface {
	DisableAll(ctx context.Context) error
}
