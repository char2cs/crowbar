package operator

import "context"

type Crasher interface {
	Crash(ctx context.Context, extension string) error
}
