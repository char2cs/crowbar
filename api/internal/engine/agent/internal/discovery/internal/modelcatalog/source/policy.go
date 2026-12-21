package source

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/manifest"
)

type Policy func(ctx context.Context) manifest.Policy
