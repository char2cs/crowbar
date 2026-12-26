package interopport

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type InteropEntry struct {
	Iface     string
	Functions []string
	Events    []string
	Provider  extension.ID
	Available bool
}
