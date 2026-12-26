package operator

import "context"

type Reinstaller interface {
	Uninstall(ctx context.Context, extension string) error
	Install(ctx context.Context, extension string) error
}
