package broker

import "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/secret"

type Backend = secret.Backend

func SystemBackend() (backend Backend) {
	return secret.System()
}
