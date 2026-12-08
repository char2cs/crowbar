package conform

import (
	"context"
	"time"
)

func timed(
	ctx context.Context,
	run func(context.Context) Step,
) Step {
	start := time.Now()
	step := run(ctx)
	step.Elapsed = time.Since(start)
	return step
}

func pass(
	name string,
	detail string,
) Step {
	return Step{Name: name, Status: StatusPass, Detail: detail}
}

func warn(
	name string,
	detail string,
) Step {
	return Step{Name: name, Status: StatusWarn, Detail: detail}
}

func fail(
	name string,
	detail string,
) Step {
	return Step{Name: name, Status: StatusFail, Detail: detail}
}

func skip(
	name string,
	detail string,
) Step {
	return Step{Name: name, Status: StatusSkip, Detail: detail}
}
