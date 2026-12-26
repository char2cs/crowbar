package step

import (
	"context"
	"time"
)

func Timed(
	ctx context.Context,
	run func(context.Context) Outcome,
) Outcome {
	start := time.Now()
	step := run(ctx)
	step.Elapsed = time.Since(start)
	return step
}

func Pass(
	name string,
	detail string,
) Outcome {
	return Outcome{Name: name, Status: StatusPass, Detail: detail}
}

func Warn(
	name string,
	detail string,
) Outcome {
	return Outcome{Name: name, Status: StatusWarn, Detail: detail}
}

func Fail(
	name string,
	detail string,
) Outcome {
	return Outcome{Name: name, Status: StatusFail, Detail: detail}
}

func Skip(
	name string,
	detail string,
) Outcome {
	return Outcome{Name: name, Status: StatusSkip, Detail: detail}
}
