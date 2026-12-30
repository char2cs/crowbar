package guard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
)

const secureScheme = "https"

type guard struct {
	dial   dialFunc
	engine Engine
}

func Guard(
	transport *http.Transport,
	engine Engine,
) (
	own *http.Transport,
) {
	own = transport.Clone()
	dial := own.DialContext
	if dial == nil {
		dial = (&net.Dialer{}).DialContext
	}
	own.DialContext = guard{dial: dial, engine: engine}.connect
	own.DialTLSContext = nil
	own.Proxy = secureOnly(own.Proxy)
	return own
}

func secureOnly(
	proxy proxyFunc,
) proxyFunc {
	return func(
		request *http.Request,
	) (
		*url.URL,
		error,
	) {
		unproxied := proxy == nil || request.URL.Scheme != secureScheme
		if unproxied {
			return nil, nil
		}
		return proxy(request)
	}
}

func (g guard) connect(
	ctx context.Context,
	network string,
	address string,
) (
	conn net.Conn,
	err error,
) {
	conn, err = g.dial(ctx, network, address)
	if err != nil {
		return nil, err
	}
	if err = g.admit(conn.RemoteAddr()); err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return conn, nil
}

func (g guard) admit(
	remote net.Addr,
) (
	err error,
) {
	to, err := netip.ParseAddrPort(remote.String())
	if err != nil {
		return fmt.Errorf("net: connected address: %w", err)
	}
	own, err := g.engine.Listening()
	if err != nil {
		return fmt.Errorf("net: own addresses: %w", err)
	}
	ours := slices.ContainsFunc(own, func(at netip.AddrPort) bool {
		return reaches(to, at)
	})
	if ours {
		return fault.Invalid{Reason: "an extension can't call Crowbar's own address"}
	}
	return nil
}

func reaches(
	to netip.AddrPort,
	own netip.AddrPort,
) bool {
	if to.Port() != own.Port() {
		return false
	}
	target := bare(to.Addr())
	listened := bare(own.Addr())
	bothLocal := local(target) && local(listened)
	return target == listened || bothLocal
}

func bare(
	address netip.Addr,
) netip.Addr {
	return address.Unmap().WithZone("")
}

func local(
	address netip.Addr,
) bool {
	return address.IsLoopback() || address.IsUnspecified()
}
