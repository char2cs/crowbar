package env

import "context"

type Servers interface {
	Names(
		ctx context.Context,
		runnerID string,
		providerID string,
	) (
		[]string,
		error,
	)
}
