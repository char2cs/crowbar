package modelcatalog

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
)

type PolicySource func(context.Context) manifest.Policy
