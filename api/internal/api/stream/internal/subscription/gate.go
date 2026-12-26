package subscription

import "context"

type Gate interface {
	Admit(
		ctx context.Context,
		scope Scope,
	) error
}
