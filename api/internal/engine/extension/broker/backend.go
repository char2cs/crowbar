package broker

import (
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"
)

type Backend = model.Backend

func SystemBackend() (backend Backend) {
	return secret.System()
}
