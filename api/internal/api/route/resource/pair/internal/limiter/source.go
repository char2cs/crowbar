package limiter

import "net/netip"

const ipv6HostBits = 64

func sourceOf(
	remoteAddr string,
) (
	source string,
) {
	peer, err := netip.ParseAddrPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	addr := peer.Addr().Unmap()
	if addr.Is4() {
		return addr.String()
	}
	return netip.PrefixFrom(addr.WithZone(""), ipv6HostBits).Masked().String()
}
