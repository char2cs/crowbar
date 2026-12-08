package contract

import "github.com/char2cs/crowbar/api/internal/domain"

type InteropEntry struct {
	Iface     string
	Functions []string
	Events    []string
	Provider  domain.ExtensionID
	Available bool
}
