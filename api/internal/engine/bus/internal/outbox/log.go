package outbox

import "context"

type Log interface {
	Append(
		ctx context.Context,
		fact Fact,
	) error
}
