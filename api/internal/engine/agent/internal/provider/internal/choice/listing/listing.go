package listing

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain/agent"
)

type Listing interface {
	List(
		ctx context.Context,
	) (
		[]agent.Provider,
		error,
	)
	Default(
		ctx context.Context,
		preferred string,
	) (
		string,
		error,
	)
	Replace(
		ctx context.Context,
		prefs []agent.ProviderPreference,
	) error
	Forget(
		ctx context.Context,
		id string,
	) error
}
