package migrator

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
)

type naming interface {
	Named(
		call scope.ContextCall,
		kind string,
		name string,
		budget time.Duration,
	) (
		built model.Context,
		err error,
	)
}
