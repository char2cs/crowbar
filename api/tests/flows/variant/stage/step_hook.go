package stage

import "context"

type StepHook func(ctx context.Context, step string) error
