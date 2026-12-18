package operation

import "context"

type OperationFinisher interface {
	Succeed(
		ctx context.Context,
		id string,
		text string,
	) error

	Fail(
		ctx context.Context,
		id string,
		reason string,
	) error
}
