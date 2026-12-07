package variant

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

const hostsDirName = "hosts"

func (l Live) startHosts(
	ctx context.Context,
	declared []scenario.Fixture,
	workdir string,
	scope *Scope,
	stack *cleanups,
) (
	hosts map[string]Host,
	err error,
) {
	hosts = map[string]Host{}
	for _, remote := range remoteHosts(declared) {
		if hosts[remote.Name], err = l.startHost(ctx, remote, workdir, scope, stack); err != nil {
			return nil, fmt.Errorf("start host %q: %w", remote.Name, err)
		}
	}
	return hosts, nil
}

func (l Live) startHost(
	ctx context.Context,
	remote scenario.HostFixture,
	workdir string,
	scope *Scope,
	stack *cleanups,
) (
	started Host,
	err error,
) {
	home, err := engine.NewHome(filepath.Join(workdir, hostsDirName, remote.Name))
	if err != nil {
		return Host{}, err
	}
	spec := engine.Spec{Binary: l.config.Binary, Home: home, Version: l.config.Version, Timeouts: l.config.Timeouts}
	url, err := l.hostEndpoint(ctx, remote, &spec)
	if err != nil {
		return Host{}, err
	}
	engineHost := fault.NewHost(spec, l.config.Start)
	if err = engineHost.Boot(ctx); err != nil {
		return Host{}, err
	}
	stack.Add(stopper(engineHost))
	if url == "" {
		if url, err = addressOf(engineHost); err != nil {
			return Host{}, err
		}
	}
	return l.pairHost(ctx, hostBoot{name: remote.Name, home: home, engine: engineHost, url: url}, scope, stack)
}

func (l Live) pairHost(
	ctx context.Context,
	boot hostBoot,
	scope *Scope,
	stack *cleanups,
) (
	paired Host,
	err error,
) {
	home := boot.home
	cli := client.CLI{Binary: l.config.Binary.Path, Dir: home.Root, Env: home.Env(nil)}
	code, err := client.MintCode(ctx, cli)
	if err != nil {
		return Host{}, err
	}
	link, err := dialLink(ctx, l.config.Resolver, cli, l.config.Version, locateEngine(boot.engine), home.Logs)
	if err != nil {
		return Host{}, err
	}
	stack.Add(func(context.Context) error { return link.Close() })
	scope.Set(scenario.HostURL(boot.name), boot.url)
	scope.Set(scenario.HostCode(boot.name), code)
	return Host{Link: link, Commands: cli}, nil
}

func (l Live) hostEndpoint(
	ctx context.Context,
	remote scenario.HostFixture,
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

func (l Live) mainHostFlag(
	ctx context.Context,
	declared []scenario.Fixture,
) (
	flag string,
	err error,
) {
	if !listensOnDevice(declared) {
		return "", nil
	}
	flag, _, err = deviceListener(ctx)
	return flag, err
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
	declared []scenario.Fixture,
) (
	remotes []scenario.HostFixture,
) {
	for _, fixture := range declared {
		remotes = append(remotes, fixture.Hosts...)
	}
	return remotes
}

func listensOnDevice(
	declared []scenario.Fixture,
) bool {
	for _, fixture := range declared {
		if fixture.Engine != nil && hasDeviceListener(fixture.Engine.Listen) {
			return true
		}
	}
	return false
}

func hasDeviceListener(
	listen []scenario.Listener,
) bool {
	for _, listener := range listen {
		if listener != scenario.ListenerUnix {
			return true
		}
	}
	return false
}
