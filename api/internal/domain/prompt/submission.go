package prompt

import "context"

type Submission struct {
	RunnerID          string
	TerminalSessionID string
}

func WithRetryOf(
	ctx context.Context,
	requestID string,
) context.Context {
	if requestID == "" {
		return ctx
	}
	return context.WithValue(ctx, retryOfKey{}, requestID)
}

func RetryOf(ctx context.Context) string {
	id, _ := ctx.Value(retryOfKey{}).(string)
	return id
}
