package interopport

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type InteropRequest struct {
	Consumer extension.ID
	Iface    string
	Function string
	Args     string
	Ordinal  int
}
