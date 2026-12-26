package operator

import "context"

type Toggler interface {
	Disable(ctx context.Context, extension string) error
	Enable(ctx context.Context, extension string) error
}
