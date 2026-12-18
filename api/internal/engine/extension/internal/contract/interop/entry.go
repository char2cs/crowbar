package interop

import "github.com/char2cs/crowbar/api/internal/domain"

type Entry struct {
	Iface     string
	Functions []string
	Events    []string
	Provider  domain.ExtensionID
	Available bool
}
