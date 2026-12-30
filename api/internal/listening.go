package internal

import (
	"fmt"
	"net"
	"net/netip"
)

func (c *Container) Listening() (
	own []netip.AddrPort,
	err error,
) {
	bound := append(c.exposure.Bound(), c.hooks.Addr())
	for _, ln := range c.listeners {
		bound = append(bound, ln.Addr())
	}
	interfaces, err := net.InterfaceAddrs()
	if err != nil {
		return nil, fmt.Errorf("internal: interfaces: %w", err)
	}
	for _, addr := range bound {
		own = append(own, reachableAt(addr, interfaces)...)
	}
	return own, nil
}

func reachableAt(
	bound net.Addr,
	interfaces []net.Addr,
) (
	at []netip.AddrPort,
) {
	tcp, isTCP := bound.(*net.TCPAddr)
	if !isTCP {
		return nil
	}
	listened := tcp.AddrPort()
	at = []netip.AddrPort{listened}
	if !listened.Addr().Unmap().IsUnspecified() {
		return at
	}
	for _, held := range interfaces {
		at = append(at, onInterface(held, listened.Port())...)
	}
	return at
}

func onInterface(
	held net.Addr,
	port uint16,
) []netip.AddrPort {
	network, isNetwork := held.(*net.IPNet)
	if !isNetwork {
		return nil
	}
	address, valid := netip.AddrFromSlice(network.IP)
	if !valid {
		return nil
	}
	return []netip.AddrPort{netip.AddrPortFrom(address.Unmap(), port)}
}
