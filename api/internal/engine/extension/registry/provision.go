package registry

import "github.com/char2cs/crowbar/api/internal/domain"

type Provision struct {
	Interface string
	Version   string
	Provider  domain.ExtensionID
	Available bool
	Functions []Function
	Events    []Event
}
