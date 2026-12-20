package delivery

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	modeldelivery "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
)

type Plan = modeldelivery.Plan[*mapping.AliasDescriptor]
