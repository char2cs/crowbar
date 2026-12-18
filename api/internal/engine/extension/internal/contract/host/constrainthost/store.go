package constrainthost

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/store/constraint/ruleset"
)

type Store interface {
	Set(
		ctx context.Context,
		extension string,
		folder string,
		rules []ruleset.Rule,
	) error
	Clear(
		ctx context.Context,
		extension string,
		folder string,
	) error
}
