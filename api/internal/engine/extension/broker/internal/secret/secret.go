package secret

import (
	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"
)

func New(backend brokermodel.Backend) *Keychain {
	return &Keychain{backend: backend}
}
