package contract

import "github.com/char2cs/crowbar/api/internal/domain"

type InteropRequest struct {
	Consumer domain.ExtensionID
	Iface    string
	Function string
	Args     string
	Ordinal  int
}
