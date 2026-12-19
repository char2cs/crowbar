package registry

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Provision struct {
	Interface string
	Version   string
	Provider  extension.ID
	Available bool
	Functions []Function
	Events    []Event
}
