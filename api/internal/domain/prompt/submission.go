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

func WithPerson(ctx context.Context) context.Context {
	return context.WithValue(ctx, personKey{}, true)
}

func FromPerson(ctx context.Context) bool {
	person, _ := ctx.Value(personKey{}).(bool)
	return person
}

func RetryOf(ctx context.Context) string {
	id, _ := ctx.Value(retryOfKey{}).(string)
	return id
}
