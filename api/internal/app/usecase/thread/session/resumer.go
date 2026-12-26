package session

import "context"

type Resumer interface {
	Resume(
		ctx context.Context,
		threadID string,
	) (
		string,
		error,
	)
	Switch(
		ctx context.Context,
		threadID string,
		providerID string,
		surface string,
	) (
		string,
		error,
	)
	Compact(
		ctx context.Context,
		threadID string,
	) error
}
