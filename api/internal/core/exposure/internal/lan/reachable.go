package lan

import (
	"net"
	"net/netip"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/gateway/transport"
)

const Scheme = "tcp://"

func IsExposed(
	host string,
) bool {
	return transport.IsNetworkExposed(Scheme + net.JoinHostPort(host, "1"))
}

func Reachable(
	bound string,
	interfaces func() ([]net.Addr, error),
) []string {
	host, port, err := net.SplitHostPort(bound)
	if err != nil {
		return nil
	}
	if !isWildcard(host) {
		return []string{bound}
	}
	addrs, err := interfaces()
	if err != nil {
		return nil
	}
	return lanAddresses(addrs, port)
}

func isWildcard(
	host string,
) bool {
	ip, err := netip.ParseAddr(strings.Trim(host, "[]"))
	return err == nil && ip.IsUnspecified()
}

func lanAddresses(
	addrs []net.Addr,
	port string,
) (out []string) {
	for _, a := range addrs {
		n, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip, ok := netip.AddrFromSlice(n.IP)
		if !ok || !isLAN(ip.Unmap()) {
			continue
		}
		out = append(out, net.JoinHostPort(ip.Unmap().String(), port))
	}
	return out
}

func isLAN(
	ip netip.Addr,
) bool {
	return ip.IsGlobalUnicast() && ip.Is4()
}
