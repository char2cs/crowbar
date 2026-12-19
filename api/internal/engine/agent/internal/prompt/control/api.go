package control

import "context"

type API interface {
	Push(
		ctx context.Context,
		runnerID string,
		values map[string]string,
	) error
	Connected(
		runnerID string,
	) bool
}
