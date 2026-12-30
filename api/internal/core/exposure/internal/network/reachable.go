package network

import (
	"net"
	"net/netip"
	"strings"

	"github.com/char2cs/crowbar/api/internal/core/gateway"
)

const Scheme = "tcp://"

func IsExposed(
	host string,
) bool {
	return gateway.IsNetworkExposed(Scheme + net.JoinHostPort(host, "1"))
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

func WithLocalName(
	bound string,
	numbers []string,
	localName func() string,
) []string {
	host, port, err := net.SplitHostPort(bound)
	nameLeadsHere := err == nil && isWildcard(host) && len(numbers) > 0
	if !nameLeadsHere {
		return numbers
	}
	name := localName()
	if name == "" {
		return numbers
	}
	return append(numbers, net.JoinHostPort(name, port))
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
