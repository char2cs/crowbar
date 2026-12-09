package prompt

import "context"

type Agents interface {
	Resolve(
		ctx context.Context,
		threadID string,
		providerID string,
	) (
		Target,
		error,
	)
}
