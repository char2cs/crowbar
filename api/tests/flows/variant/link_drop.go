package variant

import (
	"context"
	"fmt"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/proxy"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const proxyScheme = "http://"

type linkDrop struct {
	proxy   *proxy.Proxy
	streams Streams
}

func (d *linkDrop) Inject(
	ctx context.Context,
	on string,
) error {
	if err := d.proxy.Inject(ctx, on); err != nil {
		return fmt.Errorf("drop link: %w", err)
	}
	if err := d.proxy.Restore(ctx); err != nil {
		return fmt.Errorf("drop link: restore: %w", err)
	}
	if err := d.streams.Reopen(ctx); err != nil {
		return fmt.Errorf("drop link: %w", err)
	}
	return nil
}

func dropHandler(
	drop *linkDrop,
) fault.Handler {
	if drop == nil {
		return nil
	}
	return drop
}

func (l Live) routeLink(
	ctx context.Context,
	job Job,
	host *boot.Host,
	stack *cleanups,
) (
	locate func() (string, error),
	drop *linkDrop,
	err error,
) {
	if job.Case.Variant != scenario.VariantNetDrop {
		return locateEngine(host), nil, nil
	}
	target, err := addressOf(host)
	if err != nil {
		return nil, nil, fmt.Errorf("route link: %w", err)
	}
	proxy, err := proxy.StartProxy(ctx, target)
	if err != nil {
		return nil, nil, fmt.Errorf("route link: %w", err)
	}
	stack.Add(func(context.Context) error { return proxy.Close() })
	return locateProxy(proxy), &linkDrop{proxy: proxy}, nil
}

func locateEngine(
	host *boot.Host,
) func() (string, error) {
	return func() (
		address string,
		err error,
	) {
		return addressOf(host)
	}
}

func locateProxy(
	proxy *proxy.Proxy,
) func() (string, error) {
	return func() (
		address string,
		err error,
	) {
		return proxyScheme + proxy.Address(), nil
	}
}
