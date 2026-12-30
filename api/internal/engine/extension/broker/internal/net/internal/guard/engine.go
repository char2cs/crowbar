package guard

import "net/netip"

type Engine interface {
	Listening() ([]netip.AddrPort, error)
}
