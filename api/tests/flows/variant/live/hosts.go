package live

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/variant/boot"
	"github.com/char2cs/crowbar/api/tests/flows/variant/channel"
	"github.com/char2cs/crowbar/api/tests/flows/variant/endpoint"
	"github.com/char2cs/crowbar/api/tests/flows/variant/ledger"
)

const hostsDirName = "hosts"

var ErrNoBuild = errors.New("variant: no develop build is configured for the host")

func (l Live) hostRuntime(
	remote arrange.HostFixture,
) (
	binary engine.Binary,
	version engine.APIVersion,
	err error,
) {
	if remote.Build == "" {
		return l.config.Binary, l.config.Version, nil
	}
	binary, found := l.config.Builds[remote.Build]
	if !found {
		return engine.Binary{}, "", fmt.Errorf("host build %q: %w", string(remote.Build), ErrNoBuild)
	}
	return binary, engine.V0, nil
}

func (l Live) startHosts(
	ctx context.Context,
	declared []arrange.Fixture,
	workdir string,
	scope *ledger.Scope,
	stack *Cleanups,
) (
	hosts map[string]endpoint.Host,
	err error,
) {
	hosts = map[string]endpoint.Host{}
	for _, remote := range remoteHosts(declared) {
		if hosts[remote.Name], err = l.startHost(ctx, remote, workdir, scope, stack); err != nil {
			return nil, fmt.Errorf("start host %q: %w", remote.Name, err)
		}
	}
	return hosts, nil
}

func (l Live) startHost(
	ctx context.Context,
	remote arrange.HostFixture,
	workdir string,
	scope *ledger.Scope,
	stack *Cleanups,
) (
	started endpoint.Host,
	err error,
) {
	home, err := engine.NewHome(filepath.Join(workdir, hostsDirName, remote.Name))
	if err != nil {
		return endpoint.Host{}, err
	}
	binary, version, err := l.hostRuntime(remote)
	if err != nil {
		return endpoint.Host{}, err
	}
	spec := engine.Spec{Binary: binary, Home: home, Version: version, Timeouts: l.config.Timeouts}
	url, err := l.hostEndpoint(ctx, remote, &spec)
	if err != nil {
		return endpoint.Host{}, err
	}
	engineHost := fault.NewHost(spec, l.config.Start)
	if err = engineHost.Boot(ctx); err != nil {
		return endpoint.Host{}, err
	}
	stack.Add(stopper(engineHost))
	if url == "" {
		if url, err = boot.AddressOf(engineHost); err != nil {
			return endpoint.Host{}, err
		}
	}
	boot := boot.HostBoot{Name: remote.Name, Home: home, Engine: engineHost, Url: url, Binary: binary, Version: version}
	return l.pairHost(ctx, boot, scope, stack)
}

func (l Live) pairHost(
	ctx context.Context,
	boot boot.HostBoot,
	scope *ledger.Scope,
	stack *Cleanups,
) (
	paired endpoint.Host,
	err error,
) {
	home := boot.Home
	cli := client.CLI{Binary: boot.Binary.Path, Dir: home.Root, Env: home.Env(nil)}
	code, err := mintFor(ctx, cli, boot.Url)
	if err != nil {
		return endpoint.Host{}, err
	}
	link, err := channel.DialLink(ctx, l.config.Resolver, cli, boot.Version, locateEngine(boot.Engine), home.Logs)
	if err != nil {
		return endpoint.Host{}, err
	}
	stack.Add(func(context.Context) error { return link.Close() })
	scope.Set(arrange.HostURL(boot.Name), boot.Url)
	if code != "" {
		scope.Set(arrange.HostCode(boot.Name), code)
	}
	return endpoint.Host{Link: link, Commands: cli}, nil
}

func mintFor(
	ctx context.Context,
	cli client.CLI,
	address string,
) (
	code string,
	err error,
) {
	if client.IsUnixAddress(address) {
		return "", nil
	}
	return client.MintCode(ctx, cli)
}

func (l Live) hostEndpoint(
	ctx context.Context,
	remote arrange.HostFixture,
	spec *engine.Spec,
) (
	url string,
	err error,
) {
	if !remote.TLS {
		return "", nil
	}
	spec.Host, url, err = deviceListener(ctx)
	return url, err
}

func (l Live) mainDevice(
	ctx context.Context,
	declared []arrange.Fixture,
) (
	flag string,
	url string,
	err error,
) {
	if !listensOnDevice(declared) {
		return "", "", nil
	}
	return deviceListener(ctx)
}

func deviceListener(
	ctx context.Context,
) (
	flag string,
	url string,
	err error,
) {
	port, err := engine.FreePort(ctx)
	if err != nil {
		return "", "", err
	}
	flag, url = engine.DeviceListener(port)
	return flag, url, nil
}

func remoteHosts(
	declared []arrange.Fixture,
) (
	remotes []arrange.HostFixture,
) {
	for _, fixture := range declared {
		remotes = append(remotes, fixture.Hosts...)
	}
	return remotes
}

func listensOnDevice(
	declared []arrange.Fixture,
) bool {
	for _, fixture := range declared {
		if fixture.Engine != nil && hasDeviceListener(fixture.Engine.Listen) {
			return true
		}
	}
	return false
}

func hasDeviceListener(
	listen []condition.Listener,
) bool {
	for _, listener := range listen {
		if listener != condition.ListenerUnix {
			return true
		}
	}
	return false
}
